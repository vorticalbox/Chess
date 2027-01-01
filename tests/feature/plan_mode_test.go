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
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

func postPlanLegal(t *testing.T, client *laraveltest.Client, gen int64, moves []string) coachsession.PlanLegalResponse {
	t.Helper()
	body := map[string]any{"generation": gen}
	if moves != nil {
		body["moves"] = moves
	}
	res := postJSON(t, client, "/api/plan/legal", body).AssertOK()
	return res.JSON[coachsession.PlanLegalResponse]()
}

func postPlanCheck(t *testing.T, client *laraveltest.Client, gen int64, moves []string, note string) coachsession.PlanCheckResponse {
	t.Helper()
	res := postJSON(t, client, "/api/plan/check", map[string]any{
		"generation": gen,
		"moves":      moves,
		"note":       note,
	}).AssertOK()
	return res.JSON[coachsession.PlanCheckResponse]()
}

func TestPlanCheckStaleGeneration(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/plan/check", map[string]any{
		"generation": st.Generation - 1,
		"moves":      []string{"e2e4"},
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanLegalStaleGeneration(t *testing.T) {
	client := newPlayClient(t)
	before := getStatus(t, client)
	postWithCSRF(t, client, "/api/plan/legal", map[string]any{
		"generation": before.Generation - 1,
		"moves":      []string{},
	}).AssertStatus(http.StatusBadRequest)
	after := getStatus(t, client)
	if after.FEN != before.FEN || after.Generation != before.Generation || len(after.History) != len(before.History) {
		t.Fatalf("live board changed after stale legal: before fen=%q gen=%d after fen=%q gen=%d",
			before.FEN, before.Generation, after.FEN, after.Generation)
	}
}

func TestPlanCheckLeavesLiveBoardUnchanged(t *testing.T) {
	client := newPlayClient(t)
	rec := installRecordingOpponent(t, client)
	st := getStatus(t, client)
	if !st.CanPlan {
		t.Fatal("expected can_plan at game start")
	}
	rec.reset()
	legal := postPlanLegal(t, client, st.Generation, []string{"e2e4"})
	if legal.PlyCount != 1 {
		t.Fatalf("ply_count=%d", legal.PlyCount)
	}
	_ = postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "test line")
	after := getStatus(t, client)
	if after.FEN != st.FEN || after.Generation != st.Generation {
		t.Fatalf("live board mutated: fen %q -> %q, gen %d -> %d", st.FEN, after.FEN, st.Generation, after.Generation)
	}
	if len(after.History) != len(st.History) {
		t.Fatalf("history length %d -> %d", len(st.History), len(after.History))
	}
	for i := range st.History {
		if after.History[i].FEN != st.History[i].FEN ||
			after.History[i].UCI != st.History[i].UCI ||
			after.History[i].SAN != st.History[i].SAN {
			t.Fatalf("history frame %d changed: %+v -> %+v", i, st.History[i], after.History[i])
		}
	}
	if len(rec.configureCalls) != 0 || len(rec.playCalls) != 0 {
		t.Fatalf("opponent called Configure=%d PlayMove=%d", len(rec.configureCalls), len(rec.playCalls))
	}
}

func TestPlanCheckRequiresHumanTurn(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, []string{"e2e4"})
	st = getStatus(t, client)
	if st.CanPlan {
		t.Fatal("expected engine turn after seeded e2e4")
	}
	postJSON(t, client, "/api/plan/check", map[string]any{
		"generation": st.Generation,
		"moves":      []string{"e7e5"},
	}).AssertStatus(http.StatusBadRequest)
	after := getStatus(t, client)
	if after.FEN != st.FEN {
		t.Fatal("live fen changed")
	}
}

func TestPlanCheckFirstMoveWrongColor(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postWithCSRF(t, client, "/api/new_game", map[string]any{
		"generation": st.Generation,
		"color":      "black",
		"level":      "beginner",
	}).AssertOK()
	st = getStatus(t, client)
	if !st.CanPlan {
		t.Fatal("expected black human to move after new_game")
	}
	postJSON(t, client, "/api/plan/check", map[string]any{
		"generation": st.Generation,
		"moves":      []string{"e2e4"},
	}).AssertStatus(http.StatusBadRequest)
	after := getStatus(t, client)
	if after.FEN != st.FEN {
		t.Fatal("live fen changed")
	}
}

func TestPlanLegalRejectsMoreThanEight(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	moves := []string{"a2a3", "a7a6", "b2b3", "b7b6", "c2c3", "c7c6", "d2d3", "d7d6", "e2e3"}
	postJSON(t, client, "/api/plan/legal", map[string]any{
		"generation": st.Generation,
		"moves":      moves,
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanCheckRecordsMetric(t *testing.T) {
	client := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client)
	before := getProfile(t, client)
	_ = postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	after := getProfile(t, client)
	if after.PlanCheckMetrics != before.PlanCheckMetrics+1 {
		t.Fatalf("plan_check metrics %d -> %d, want +1", before.PlanCheckMetrics, after.PlanCheckMetrics)
	}
}

func TestPlanLegalStepping(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	twoPly := postPlanLegal(t, client, st.Generation, []string{"e2e4", "e7e5"})
	if twoPly.PlyCount != 2 || len(twoPly.SANList) != 2 {
		t.Fatalf("two ply prefix: ply=%d san=%v", twoPly.PlyCount, twoPly.SANList)
	}
	seedMainlineHistory(t, client, "5k2/4P3/8/8/8/8/8/4K3 w - - 0 1", nil)
	st = getStatus(t, client)
	res := postPlanLegal(t, client, st.Generation, []string{"e7e8q"})
	if len(res.SANList) != 1 || !strings.Contains(res.SANList[0], "Q") {
		t.Fatalf("san_list=%v", res.SANList)
	}
	mat, err := engine.MaterialSnapshot(res.FEN)
	if err != nil {
		t.Fatal(err)
	}
	if res.Material.WhiteMaterial != mat.WhiteMaterial {
		t.Fatalf("material mismatch")
	}
	raw := postJSON(t, client, "/api/plan/legal", map[string]any{
		"generation": st.Generation,
		"moves":      []string{},
	}).AssertOK().Body
	if strings.Contains(raw, `"san_list":null`) || strings.Contains(raw, `"white_captured":null`) {
		t.Fatalf("null arrays in legal response: %s", raw)
	}
}

func TestPlanLegalGameOverStop(t *testing.T) {
	client := newPlayClient(t)

	t.Run("checkmate", func(t *testing.T) {
		st := getStatus(t, client)
		postWithCSRF(t, client, "/api/new_game", map[string]any{
			"generation": st.Generation,
			"color":      "black",
			"level":      "beginner",
		}).AssertOK()
		seedMainlineHistory(t, client, coachstore.StandardStartFEN, []string{"f2f3", "e7e5", "g2g4"})
		st = getStatus(t, client)
		if st.HumanColor != "black" || !st.CanPlan {
			t.Fatalf("want black human to move; human=%q can_plan=%v", st.HumanColor, st.CanPlan)
		}
		term := postPlanLegal(t, client, st.Generation, []string{"d8h4"})
		if !term.IsGameOver || term.Termination != "checkmate" {
			t.Fatalf("termination=%q is_over=%v", term.Termination, term.IsGameOver)
		}
		if len(term.LegalMoves) != 0 {
			t.Fatal("expected empty legal_moves")
		}
		postJSON(t, client, "/api/plan/legal", map[string]any{
			"generation": st.Generation,
			"moves":      []string{"d8h4", "e1e2"},
		}).AssertStatus(http.StatusBadRequest)
		_ = postPlanCheck(t, client, st.Generation, []string{"d8h4"}, "")
		checkExtra := postJSON(t, client, "/api/plan/check", map[string]any{
			"generation": st.Generation,
			"moves":      []string{"d8h4", "e1e2"},
		}).AssertStatus(http.StatusBadRequest)
		if !strings.Contains(checkExtra.Body, "plan cannot continue after the game is over") {
			t.Fatalf("check extra-ply message = %q", checkExtra.Body)
		}
	})

	t.Run("stalemate", func(t *testing.T) {
		st := getStatus(t, client)
		seedMainlineHistory(t, client, "7k/6K1/6Q1/8/8/8/8/8 w - - 0 1", nil)
		st = getStatus(t, client)
		term := postPlanLegal(t, client, st.Generation, []string{"g7f8"})
		if !term.IsGameOver || term.Termination != "stalemate" {
			t.Fatalf("termination=%q is_over=%v", term.Termination, term.IsGameOver)
		}
		postJSON(t, client, "/api/plan/legal", map[string]any{
			"generation": st.Generation,
			"moves":      []string{"g7f8", "f8g7"},
		}).AssertStatus(http.StatusBadRequest)
	})

	t.Run("insufficient_material", func(t *testing.T) {
		st := getStatus(t, client)
		seedMainlineHistory(t, client, "4k3/8/8/3p4/4K3/8/8/8 w - - 0 1", nil)
		st = getStatus(t, client)
		term := postPlanLegal(t, client, st.Generation, []string{"e4d5"})
		if !term.IsGameOver || term.Termination != "insufficient_material" {
			t.Fatalf("termination=%q is_over=%v", term.Termination, term.IsGameOver)
		}
	})

	t.Run("fifty_move", func(t *testing.T) {
		st := getStatus(t, client)
		seedMainlineHistory(t, client, "8/8/8/4k3/8/8/4K3/7R w - - 99 100", nil)
		st = getStatus(t, client)
		term := postPlanLegal(t, client, st.Generation, []string{"h1h2"})
		if !term.IsGameOver || term.Termination != "fifty_move" {
			t.Fatalf("termination=%q is_over=%v", term.Termination, term.IsGameOver)
		}
		if term.Termination == "fivefold" || term.Termination == "seventyfive_move" {
			t.Fatalf("raw termination alias leaked: %q", term.Termination)
		}
		postJSON(t, client, "/api/plan/legal", map[string]any{
			"generation": st.Generation,
			"moves":      []string{"h1h2", "e5e4"},
		}).AssertStatus(http.StatusBadRequest)
	})
}

func TestPlanCheckNoLLMCall(t *testing.T) {
	client := newPlayClient(t)
	var chatCalls atomic.Int32
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		chatCalls.Add(1)
		return coachllm.ChatResponse{Content: "should not run"}, nil
	}
	swapCoachLLM(t, client, llm)
	st := getStatus(t, client)
	_ = postPlanCheck(t, client, st.Generation, []string{"d2d4"}, "")
	if chatCalls.Load() != 0 {
		t.Fatalf("llm chat calls = %d", chatCalls.Load())
	}
}

func TestPlanPostRequiresCSRF(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	body := map[string]any{
		"generation": st.Generation,
		"moves":      []string{},
	}
	assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").
		PostJSON("/api/plan/legal", body))
	assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").
		PostJSON("/api/plan/check", map[string]any{
			"generation": st.Generation,
			"moves":      []string{"e2e4"},
		}))
	postWithCSRF(t, client, "/api/plan/legal", body).AssertOK()
}

func TestPlanCheckHoldsJSONNullBreakFields(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	raw := postJSON(t, client, "/api/plan/check", map[string]any{
		"generation": st.Generation,
		"moves":      []string{"e2e4"},
	}).AssertOK().Body
	var decoded map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatal(err)
	}
	if string(decoded["break_kind"]) != "null" {
		t.Fatalf("break_kind = %s", decoded["break_kind"])
	}
}

func getProfile(t *testing.T, client *laraveltest.Client) coachsession.ProfileResponse {
	t.Helper()
	return client.GetJSON("/api/profile").AssertOK().JSON[coachsession.ProfileResponse]()
}

func TestCanPlanFlag(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	if !st.CanPlan {
		t.Fatal("expected can_plan at start")
	}
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, []string{"e2e4"})
	st = getStatus(t, client)
	if st.CanPlan {
		t.Fatal("expected can_plan false when it is the engine's turn")
	}
}
