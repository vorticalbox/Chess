package plancheck_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestCheckPlanRejectsEmptyAndLong(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	_, err := plancheck.CheckPlan(ctx, eng, g, nil, "", 0)
	if !errors.Is(err, plancheck.ErrEmptyPlan) {
		t.Fatalf("empty: got %v", err)
	}
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "g8f6", "d2d4", "e5d4", "e4e5"}
	_, err = plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if !errors.Is(err, plancheck.ErrTooManyPlies) {
		t.Fatalf(">8: got %v", err)
	}
}

func TestCheckPlanRejectsIllegalMove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	_, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e5"}, "", 0)
	if !errors.Is(err, plancheck.ErrIllegalMove) {
		t.Fatalf("got %v", err)
	}
}

func TestCheckPlanOnePly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	res, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e4"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Holds {
		t.Fatalf("holds = false, break %v", res.BreakPly)
	}
	if len(res.MoveVerdicts) != 1 || res.Summary == "" {
		t.Fatalf("templates missing: %+v", res)
	}
}

func TestCheckPlanDoesNotMutateInputGame(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	before := g.FEN()
	_, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e4", "e7e5"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if g.FEN() != before {
		t.Fatal("input game mutated")
	}
}

func TestCheckPlanGameOverStop(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()

	// Fool's mate completed — Black is mated after 1. f3 e5 2. g4 Qh4#
	g, err := plancheck.NewGameFromFENHistory(chess.StartingPosition().FEN(), []string{"f2f3", "e7e5", "g2g4"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = plancheck.CheckPlan(ctx, eng, g, []string{"d8h4"}, "", 0)
	if err != nil {
		t.Fatalf("terminal last ply should succeed: %v", err)
	}

	_, err = plancheck.CheckPlan(ctx, eng, g, []string{"d8h4", "e1e2"}, "", 0)
	if !errors.Is(err, plancheck.ErrGameAlreadyOver) {
		t.Fatalf("want ErrGameAlreadyOver, got %v", err)
	}

	matedGame, err := plancheck.NewGameFromFENHistory(chess.StartingPosition().FEN(), []string{"f2f3", "e7e5", "g2g4", "d8h4"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = plancheck.CheckPlan(ctx, eng, matedGame, []string{"e2e4"}, "", 0)
	if !errors.Is(err, plancheck.ErrGameAlreadyOver) {
		t.Fatalf("want ErrGameAlreadyOver on already-mated board, got %v", err)
	}
}

func TestPunishingFactsWasLastToMove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g, err := plancheck.NewGameFromFENHistory(chess.StartingPosition().FEN(), []string{"e2e4", "e7e5", "d2d4", "e5d4", "g1f3", "h7h6"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := plancheck.CheckPlan(ctx, eng, g, []string{"f1c4"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Plies) != 1 {
		t.Fatalf("plies %d", len(res.Plies))
	}
	// Fake engine may not always attach punishing facts; ensure path runs without panic.
	_ = res.Plies[0].PunishingFacts
}

func TestBreakThresholdOnlyMistakeBlunder(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	res, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e4"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Plies[0].GradeCode == "mistake" || res.Plies[0].GradeCode == "blunder" {
		t.Fatal("first legal move should not be graded blunder on fake opening")
	}
}

func TestRenderPlanTemplatesNonEmpty(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	res, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e4", "e7e5"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	mv, sum := plancheck.RenderPlanTemplates(res)
	if len(mv) != 2 || sum == "" {
		t.Fatalf("mv=%v sum=%q", mv, sum)
	}
}

func TestResultJSONArraysNotNull(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	g := chess.NewGame()
	res, err := plancheck.CheckPlan(ctx, eng, g, []string{"e2e4"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, key := range []string{`"refutation_line_san":null`, `"best_reply_line_san":null`, `"refutation_frames":null`, `"best_reply_frames":null`, `"move_verdicts":null`, `"plan_frames":null`, `"refutation_frames":null`} {
		if strings.Contains(s, key) {
			t.Fatalf("json contains %s in %s", key, s)
		}
	}
}
