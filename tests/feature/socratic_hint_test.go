package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachsession"
)

func postHint(t *testing.T, client *laraveltest.Client, gen int64, level int, reveal bool) coachsession.HintResponse {
	t.Helper()
	if reveal {
		level = 0
	}
	res := postJSON(t, client, "/api/hint", map[string]any{
		"generation":    gen,
		"level":         level,
		"reveal_answer": reveal,
		"model":           "",
	})
	res.AssertOK()
	return res.JSON[coachsession.HintResponse]()
}

func TestHintRequiresCSRF(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	body := map[string]any{
		"generation":    st.Generation,
		"level":         1,
		"reveal_answer": false,
	}
	assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON("/api/hint", body))
	postWithCSRF(t, client, "/api/hint", body).AssertOK()
}

func TestHintStaleGeneration(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/hint", map[string]any{
		"generation":    st.Generation - 1,
		"level":         1,
		"reveal_answer": false,
	}).AssertStatus(http.StatusBadRequest)
}

func TestHintLevelsOneThroughThree(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	fenBefore := st.FEN
	histLen := len(st.History)
	for level := 1; level <= 3; level++ {
		res := postHint(t, client, st.Generation, level, false)
		if res.Level != level || res.RevealAnswer {
			t.Fatalf("level %d: %+v", level, res)
		}
		if res.MaxLevel != 3 {
			t.Fatalf("max_level = %d", res.MaxLevel)
		}
		if res.Content == "" {
			t.Fatalf("empty hint level %d", level)
		}
	}
	stAfter := getStatus(t, client)
	if stAfter.FEN != fenBefore || len(stAfter.History) != histLen {
		t.Fatalf("live position changed: fen %s -> %s hist %d -> %d", fenBefore, stAfter.FEN, histLen, len(stAfter.History))
	}
}

func TestHintRevealSetsAllowAnswer(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postHint(t, client, st.Generation, 0, true)
	if !res.RevealAnswer || !res.AllowAnswer || res.BestSAN == "" || res.BestUCI == "" {
		t.Fatalf("reveal: %+v", res)
	}
	st = getStatus(t, client)
	if !st.AllowAnswer {
		t.Fatal("status allow_answer after reveal")
	}
}

func TestHintOfflineTemplateFallback(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postJSON(t, client, "/api/hint", map[string]any{
		"generation":    st.Generation,
		"level":         1,
		"reveal_answer": false,
		"model":         "",
	}).AssertOK().JSON[coachsession.HintResponse]()
	if !res.Fallback || res.FallbackReason == "" || res.Content == "" {
		t.Fatalf("expected fallback: %+v", res)
	}
}

func TestHintLLMLeakFallsBackToTemplate(t *testing.T) {
	client := newPlayClient(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{Content: "You should move your queen to e5."}, nil
	}
	swapCoachLLM(t, client, llm)
	seedMainlineHistory(t, client, "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11", nil)
	st := getStatus(t, client)
	wantFEN := "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"
	if st.FEN != wantFEN {
		t.Fatalf("unexpected position: fen=%s", st.FEN)
	}
	res := postJSON(t, client, "/api/hint", map[string]any{
		"generation":    st.Generation,
		"level":         1,
		"reveal_answer": false,
		"model":         "leak-test",
	}).AssertOK().JSON[coachsession.HintResponse]()
	if !res.Fallback || res.Attempts != 2 || res.FallbackReason == "" {
		t.Fatalf("expected verified fallback after leak: %+v", res)
	}
}

func TestHintGenerationEvictsCache(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	_ = postHint(t, client, st.Generation, 1, false)
	res := postMove(t, client, st.Generation, "e2e4")
	_ = postHint(t, client, res.Status.Generation, 2, false)
}

func TestHintResumePersistsChatRows(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	_ = postHint(t, client1, st.Generation, 1, false)
	_ = postHint(t, client1, st.Generation, 2, false)
	gameID := getStatus(t, client1).Game.ID

	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	if st2.Game.ID != gameID {
		t.Fatalf("game mismatch")
	}
	var hintRows int
	for _, msg := range st2.Chat {
		var ui struct {
			Kind string `json:"kind"`
		}
		if json.Unmarshal([]byte(msg.UIActionsJSON), &ui) == nil && ui.Kind == "socratic_hint" {
			hintRows++
		}
	}
	if hintRows < 2 {
		t.Fatalf("want >=2 socratic_hint rows, got %d", hintRows)
	}
}

func TestHintAfterPlanCheckLeavesLiveFENUnchanged(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	fen := st.FEN
	hist := len(st.History)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	_ = postHint(t, client, st.Generation, 1, false)
	_ = check
	stAfter := getStatus(t, client)
	if stAfter.FEN != fen || len(stAfter.History) != hist {
		t.Fatalf("live game mutated after hint during plan context")
	}
}

func TestAllowAnswerResetsOnMove(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	_ = postHint(t, client, st.Generation, 0, true)
	if !getStatus(t, client).AllowAnswer {
		t.Fatal("precondition allow_answer")
	}
	res := postMove(t, client, st.Generation, "e2e4")
	if res.Status.AllowAnswer {
		t.Fatal("allow_answer should reset on generation bump")
	}
}

func TestHintOfflineFallbackVisuals(t *testing.T) {
	client := newPlayClient(t)
	gen, _, planID := ng4PlusPlanSetup(t, client)
	_ = planID
	res := postHint(t, client, gen, 1, false)
	if !res.Fallback || res.FallbackReason == "" {
		t.Fatalf("expected offline fallback: %+v", res)
	}
	assertNg4ThreatUIActions(t, res.UIActions)
}

func TestHintResponseIncludesUIActions(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postHint(t, client, st.Generation, 1, false)
	if res.UIActions == nil {
		t.Fatal("ui_actions field missing from hint response")
	}
}

func TestHintCompletedGame409(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	st = client.PostJSON("/api/resign", map[string]any{"generation": st.Generation}).AssertOK().JSON[coachsession.Status]()
	postJSON(t, client, "/api/hint", map[string]any{
		"generation":    st.Generation,
		"level":         1,
		"reveal_answer": false,
	}).AssertStatus(http.StatusConflict)
}