package plancheck

import (
	"context"
	"testing"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
)

func TestOpponentForcedSingleMove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	pos, err := chess.ParseFEN("7k/8/6K1/6Q1/8/8/8/8 b - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	if len(pos.LegalMoves()) != 1 {
		t.Fatalf("want 1 legal move, got %d", len(pos.LegalMoves()))
	}
	move := pos.LegalMoves()[0]
	ply := &PlyResult{
		PlyIndex:          1,
		RefutationLineSAN: []string{},
		BestReplyLineSAN:  []string{},
		RefutationFrames:  []ReplayFrameJSON{},
		BestReplyFrames:   []ReplayFrameJSON{},
	}
	if err := evaluateOpponentPly(ctx, eng, pos, move, ply, chess.Black, nil, 500); err != nil {
		t.Fatal(err)
	}
	if ply.OppClass != "forced" {
		t.Fatalf("opp class %q", ply.OppClass)
	}
}
