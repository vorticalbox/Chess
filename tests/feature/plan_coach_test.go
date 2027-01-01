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
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
	"github.com/vorticalbox/chess/services"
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

func ng4PlusPlanSetup(t *testing.T, client *laraveltest.Client) (gen int64, fen string, planID string) {
	t.Helper()
	st := getStatus(t, client)
	postWithCSRF(t, client, "/api/new_game", map[string]any{
		"generation": st.Generation,
		"color":      "black",
		"level":      st.Game.LevelKey,
	}).AssertOK()
	const anchor = "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	line := []string{"a1f1", "g1h2", "f6g4"}
	seedMainlineHistory(t, client, anchor, nil)
	st = getStatus(t, client)
	if st.FEN != anchor {
		t.Fatalf("fen %s want %s", st.FEN, anchor)
	}
	if !st.CanPlan {
		t.Fatal("human (black) should be able to plan on this position")
	}
	check := postPlanCheck(t, client, st.Generation, line, "")
	if !strings.Contains(check.Summary, "Ng4") && !strings.Contains(check.Summary, "ng4") {
		t.Logf("plan summary (non-fatal): %q", check.Summary)
	}
	wasLast := true
	facts := plancoach.PlanCoachFacts{
		BreakPly: 2,
		Punishing: &plancheck.PunishingFacts{
			FromSquare:    "h3",
			ToSquare:      "g4",
			WasLastToMove: &wasLast,
		},
		Result: plancheck.Result{
			StartFEN: anchor,
			Plies: []plancheck.PlyResult{{
				PlyIndex: 2,
				PunishingFacts: &plancheck.PunishingFacts{
					FromSquare:    "h3",
					ToSquare:      "g4",
					WasLastToMove: &wasLast,
				},
				RefutationFrames: []plancheck.ReplayFrameJSON{{
					UCI:  "h3g4",
					SAN:  "hxg4",
					From: "h3",
					To:   "g4",
					FEN:  anchor,
				}},
			}},
		},
	}
	svc := services.From(client.Context())
	if !svc.Session.OverridePlanCoachFacts(check.PlanID, facts) {
		t.Fatal("failed to seed Ng4+ coach facts on plan cache")
	}
	return st.Generation, st.FEN, check.PlanID
}

func assertNg4ThreatUIActions(t *testing.T, actions []coachuitools.UIAction) {
	t.Helper()
	if len(actions) == 0 {
		t.Fatal("expected ui_actions")
	}
	raw, err := json.Marshal(actions)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	var haveHL, haveArrow bool
	for _, a := range decoded {
		switch a["type"] {
		case "highlight_squares":
			sqs, _ := a["squares"].([]any)
			if len(sqs) == 2 && sqs[0] == "h3" && sqs[1] == "g4" {
				haveHL = true
			}
		case "draw_arrows":
			arrows, _ := a["arrows"].([]any)
			if len(arrows) == 1 {
				ar, _ := arrows[0].(map[string]any)
				if ar["from"] == "h3" && ar["to"] == "g4" {
					haveArrow = true
				}
			}
		}
	}
	if !haveHL || !haveArrow {
		t.Fatalf("want h3/g4 highlight+arrow, got %s", string(raw))
	}
}

func TestPlanCoachOfflineNg4FallbackVisuals(t *testing.T) {
	client := newPlayClient(t)
	gen, _, planID := ng4PlusPlanSetup(t, client)
	res := postPlanCoach(t, client, gen, planID, "nudge")
	if !res.Fallback || res.FallbackReason == "" {
		t.Fatalf("expected offline fallback: %+v", res)
	}
	assertNg4ThreatUIActions(t, res.UIActions)
}

func TestPlanCoachOpenForkSeedFromSavedPlanWithoutChat(t *testing.T) {
	client := newPlayClient(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{
			Content: "Try exploring your plan on a fork.",
			ToolCalls: []coachllm.ToolCall{{
				Name:      "open_fork",
				Arguments: []byte(`{"label":"Try e4","seed_moves":["e4"]}`),
			}},
		}, nil
	}
	swapCoachLLM(t, client, llm)
	st := getStatus(t, client)
	if st.AllowAnswer {
		t.Fatal("precondition: allow_answer must be false")
	}
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	res := postPlanCoach(t, client, st.Generation, check.PlanID, "nudge")
	if res.AllowAnswer {
		t.Fatal("nudge must not set allow_answer")
	}
	raw, err := json.Marshal(res.UIActions)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	var haveOpenFork bool
	for _, a := range decoded {
		if a["type"] == coachuitools.TypeOpenFork {
			haveOpenFork = true
		}
	}
	if !haveOpenFork {
		t.Fatalf("expected open_fork for saved-plan e4 seed without chat mention, got %s", string(raw))
	}
}

func TestPlanCoachResponseIncludesUIActionsWithTools(t *testing.T) {
	client := newPlayClient(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		if len(req.Tools) == 0 {
			t.Fatal("plan coach should register visual tools")
		}
		return coachllm.ChatResponse{
			Content: "Your knight is loose on g4.",
			ToolCalls: []coachllm.ToolCall{{
				Name: "highlight_squares",
				Arguments: []byte(`{"squares":["g4"],"role":"focus"}`),
			}},
		}, nil
	}
	swapCoachLLM(t, client, llm)
	st := getStatus(t, client)
	check := postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	res := postPlanCoach(t, client, st.Generation, check.PlanID, "answer")
	if len(res.UIActions) == 0 {
		t.Fatalf("expected ui_actions: %+v", res)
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