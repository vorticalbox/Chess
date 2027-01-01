package coachsession

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
)

type countingAnalysisEngine struct {
	inner    engine.AnalysisEngine
	topMoves atomic.Int64
}

func (c *countingAnalysisEngine) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]engine.EngineLine, error) {
	c.topMoves.Add(1)
	return c.inner.TopMoves(ctx, pos, k, nodes)
}

func (c *countingAnalysisEngine) EvaluateMove(ctx context.Context, pos *chess.Position, move *chess.Move, nodes int) (engine.EngineLine, error) {
	return c.inner.EvaluateMove(ctx, pos, move, nodes)
}

func (c *countingAnalysisEngine) EvaluateBoard(ctx context.Context, pos *chess.Position, nodes int) (engine.BoardEval, error) {
	return c.inner.EvaluateBoard(ctx, pos, nodes)
}

func (c *countingAnalysisEngine) NullMoveThreat(ctx context.Context, pos *chess.Position, nodes int) (*engine.EngineLine, error) {
	return c.inner.NullMoveThreat(ctx, pos, nodes)
}

func (c *countingAnalysisEngine) Name() string { return c.inner.Name() }

func (c *countingAnalysisEngine) Close() error { return c.inner.Close() }

func TestPlanCoachFactsCachedAcrossLevels_NoExtraTopMoves(t *testing.T) {
	store := openTestCoachStore(t)
	counting := &countingAnalysisEngine{inner: engine.NewFakeAnalysisEngine()}
	s, err := NewChessCoachSession(counting, engine.NewFakeOpponentEngine(), store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	if err := s.opponent.Configure(context.Background(), mustPreset(t, "beginner")); err != nil {
		t.Fatalf("configure: %v", err)
	}

	ctx := context.Background()
	gen := s.Generation()
	check, err := s.CheckPlan(ctx, gen, []string{"e2e4"}, "")
	if err != nil {
		t.Fatalf("check plan: %v", err)
	}
	afterCheck := counting.topMoves.Load()

	for i, level := range []string{"nudge", "pointer", "answer"} {
		if _, err := s.PlanCoach(ctx, gen, check.PlanID, level, ""); err != nil {
			t.Fatalf("plan coach %s: %v", level, err)
		}
		now := counting.topMoves.Load()
		switch i {
		case 0:
			if want := afterCheck + 1; now != want {
				t.Fatalf("after %s TopMoves = %d, want %d (plan check + one facts build)", level, now, want)
			}
		default:
			if now != afterCheck+1 {
				t.Fatalf("after %s TopMoves = %d, want %d (reused cached facts)", level, now, afterCheck+1)
			}
		}
	}
}