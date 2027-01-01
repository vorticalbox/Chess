package planchat_test

import (
	"context"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// startE4BestAnalysis forces e2e4 as best at the initial position only.
type startE4BestAnalysis struct {
	engine.AnalysisEngine
}

func (a *startE4BestAnalysis) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]engine.EngineLine, error) {
	if pos != nil && pos.FEN() == chess.StartingPosition().FEN() {
		if k <= 0 {
			k = 1
		}
		return []engine.EngineLine{{
			PV:  []string{"e2e4"},
			SAN: []string{"e4"},
		}}, nil
	}
	return a.AnalysisEngine.TopMoves(ctx, pos, k, nodes)
}

func TestVerifierFactsForVisualsUsesLiveBestNotPlanBreakBest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	startFEN := chess.StartingPosition().FEN()
	breakPly := 2
	plan := &plancoach.PlanCoachFacts{
		BreakPly:   2,
		BestSAN:    "d4",
		BestUCI:    "d2d4",
		BestOrigin: "d2",
		BestDest:   "d4",
		Result: plancheck.Result{
			StartFEN: startFEN,
			Plies: []plancheck.PlyResult{
				{PlyIndex: 0, SAN: "Nf3", UCI: "g1f3", Side: "player"},
				{PlyIndex: 1, SAN: "d5", UCI: "d7d5", Side: "opponent"},
				{PlyIndex: 2, SAN: "Ng5", UCI: "f3g5", Side: "player"},
			},
			BreakPly: &breakPly,
		},
	}
	ana := &startE4BestAnalysis{AnalysisEngine: engine.NewFakeAnalysisEngine()}
	input := planchat.ChatInput{
		FEN:             startFEN,
		AllowAnswer:     false,
		ActivePlanFacts: plan,
	}
	vf, err := planchat.VerifierFactsForVisuals(ctx, ana, input, false)
	if err != nil {
		t.Fatalf("VerifierFactsForVisuals: %v", err)
	}
	if vf == nil {
		t.Fatal("expected visual facts")
	}
	if vf.BestSAN != "e4" || vf.BestUCI != "e2e4" {
		t.Fatalf("live best not applied: BestSAN=%q BestUCI=%q", vf.BestSAN, vf.BestUCI)
	}
	if vf.BestSAN == plan.BestSAN {
		t.Fatal("plan-break best must not be used for visual leak checks at live position")
	}

	pos, err := chess.ParseFEN(startFEN)
	if err != nil {
		t.Fatal(err)
	}
	arrow := coachuitools.DrawArrowsAction{
		Type: coachuitools.TypeDrawArrows,
		Arrows: []coachuitools.Arrow{{
			From: "e2",
			To:   "e4",
			Role: "focus",
		}},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{arrow}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanChat,
		AllowAnswer: false,
		PlanFacts:   vf,
		PlayerText:  "My plan is Nf3 d5 Ng5",
	})
	if len(out) != 0 {
		t.Fatalf("e2-e4 arrow leaking live best should be stripped, got %+v", out)
	}
	line := coachuitools.ShowLineAction{
		Type:  coachuitools.TypeShowLine,
		Moves: []string{"e4"},
	}
	out = coachuitools.FilterSocratic(pos, []coachuitools.UIAction{line}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanChat,
		AllowAnswer: false,
		PlanFacts:   vf,
		PlayerText:  "My plan is Nf3 d5 Ng5",
	})
	if len(out) != 0 {
		t.Fatalf("show_line e4 should be stripped, got %+v", out)
	}
}

func TestVerifierFactsForVisualsAllowsRevealAtLiveBest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	startFEN := chess.StartingPosition().FEN()
	ana := &startE4BestAnalysis{AnalysisEngine: engine.NewFakeAnalysisEngine()}
	input := planchat.ChatInput{FEN: startFEN, AllowAnswer: true}
	vf, err := planchat.VerifierFactsForVisuals(ctx, ana, input, true)
	if err != nil {
		t.Fatalf("VerifierFactsForVisuals: %v", err)
	}
	if vf != nil {
		t.Fatalf("allow_answer should not build filter facts, got %+v", vf)
	}
	pos, _ := chess.ParseFEN(startFEN)
	line := coachuitools.ShowLineAction{Type: coachuitools.TypeShowLine, Moves: []string{"e4"}}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{line}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanChat,
		AllowAnswer: true,
	})
	if len(out) != 1 {
		t.Fatalf("allow_answer should keep show_line, got %+v", out)
	}
}