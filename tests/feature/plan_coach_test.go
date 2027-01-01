package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachsession"
)

func postPlanCoach(t *testing.T, client *laraveltest.Client, gen int64, planID, level string) coachsession.PlanCoachResponse {
	t.Helper()
	res := postJSON(t, client, "/api/plan/coach", map[string]any{
		"generation": gen,
		"plan_id":    planID,
		"level":      level,
		"model":      "",
	})
	res.AssertOK()
	return res.JSON[coachsession.PlanCoachResponse]()
}

func TestPlanCoachRequiresCSRF(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	body := map[string]any{
		"generation": st.Generation,
		"plan_id":    check.PlanID,
		"level":      "nudge",
	}
	assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON("/api/plan/coach", body))
	postWithCSRF(t, client, "/api/plan/coach", body).AssertOK()
}

func TestPlanCoachStaleGeneration(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	postJSON(t, client, "/api/plan/coach", map[string]any{
		"generation": st.Generation - 1,
		"plan_id":    check.PlanID,
		"level":      "nudge",
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanCoachUnknownPlanID(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/plan/coach", map[string]any{
		"generation": st.Generation,
		"plan_id":    "not-a-real-plan",
		"level":      "nudge",
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanCoachCacheHitNudgeThenPointer(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	nudge := postPlanCoach(t, client, st.Generation, check.PlanID, "nudge")
	pointer := postPlanCoach(t, client, st.Generation, check.PlanID, "pointer")
	if nudge.Content == "" || pointer.Content == "" {
		t.Fatalf("empty coach content: nudge=%q pointer=%q", nudge.Content, pointer.Content)
	}
	if nudge.Level != "nudge" || pointer.Level != "pointer" {
		t.Fatalf("levels: %+v %+v", nudge, pointer)
	}
}

func TestPlanCoachOfflineTemplateFallback(t *testing.T) {
	client := newPlayClient(t)
	var chatCalls atomic.Int32
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		chatCalls.Add(1)
		return coachllm.ChatResponse{Content: "Play Qxe5 now."}, nil
	}
	swapCoachLLM(t, client, llm)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"d2d4"}, "")
	res := postPlanCoach(t, client, st.Generation, check.PlanID, "nudge")
	if !res.Fallback || res.FallbackReason == "" || res.Content == "" {
		t.Fatalf("expected fallback template: %+v", res)
	}
	if chatCalls.Load() == 0 && res.Attempts != 1 {
		t.Fatalf("unexpected attempts without LLM: %+v", res)
	}
	if strings.Contains(res.Content, check.Summary) {
		t.Fatalf("plan coach must not return plan check summary")
	}
}

func TestPlanCoachAnswerSetsAllowAnswer(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	if st.AllowAnswer {
		t.Fatal("allow_answer should start false")
	}
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	ans := postPlanCoach(t, client, st.Generation, check.PlanID, "answer")
	if !ans.AllowAnswer {
		t.Fatalf("answer response: %+v", ans)
	}
	st = getStatus(t, client)
	if !st.AllowAnswer {
		t.Fatal("status allow_answer not set")
	}
}

func TestPlanCoachResumePersistsChatRows(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	check := postPlanCheck(t, client1, st.Generation, []string{"e2e4"}, "note")
	_ = postPlanCoach(t, client1, st.Generation, check.PlanID, "nudge")
	_ = postPlanCoach(t, client1, st.Generation, check.PlanID, "pointer")
	_ = postPlanCoach(t, client1, st.Generation, check.PlanID, "answer")
	gameID := getStatus(t, client1).Game.ID

	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	if st2.Game.ID != gameID {
		t.Fatalf("game id mismatch %s vs %s", st2.Game.ID, gameID)
	}
	var planRows int
	levels := map[string]bool{}
	for _, msg := range st2.Chat {
		if msg.Role != "coach" {
			continue
		}
		var ui struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal([]byte(msg.UIActionsJSON), &ui); err != nil || ui.Kind != "plan_coach" {
			continue
		}
		planRows++
		var full struct {
			Level string `json:"level"`
		}
		_ = json.Unmarshal([]byte(msg.UIActionsJSON), &full)
		levels[full.Level] = true
		if msg.GameID == "" || msg.BranchID == "" {
			t.Fatalf("missing game/branch on chat row: %+v", msg)
		}
	}
	if planRows != 3 {
		t.Fatalf("want 3 plan_coach rows, got %d chat=%+v", planRows, st2.Chat)
	}
	for _, level := range []string{"nudge", "pointer", "answer"} {
		if !levels[level] {
			t.Fatalf("missing level %s in %+v", level, levels)
		}
	}
}

func TestPlanCoachDoesNotMergeIntoMoveCoachCards(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	card := client.PostJSON("/api/move/coach", map[string]any{
		"generation": res.Status.Generation,
		"ply":        res.Grade.Ply,
	}).AssertOK().JSON[coachsession.CoachCard]()
	check := postPlanCheck(t, client, res.Status.Generation, []string{"d2d4"}, "")
	_ = postPlanCoach(t, client, res.Status.Generation, check.PlanID, "nudge")
	st = getStatus(t, client)
	var moveCoachContent string
	for _, c := range st.CoachingCards {
		if c.PlyIndex == res.Grade.Ply && c.Content != "" && c.GradeCode != "" {
			moveCoachContent = c.Content
		}
	}
	if moveCoachContent != card.Content {
		t.Fatalf("move coach card overwritten: got %q want %q cards=%+v", moveCoachContent, card.Content, st.CoachingCards)
	}
}

func TestPlanCoachCompletedGame409(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	st = client.PostJSON("/api/resign", map[string]any{"generation": st.Generation}).AssertOK().JSON[coachsession.Status]()
	postJSON(t, client, "/api/plan/coach", map[string]any{
		"generation": st.Generation,
		"plan_id":    check.PlanID,
		"level":      "nudge",
	}).AssertStatus(http.StatusConflict)
}