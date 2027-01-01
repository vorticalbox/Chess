package plancoach_test

import (
	"context"
	"testing"
	"time"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

const c6FEN = "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"

func gameAtFEN(t *testing.T, fen string) *chess.Game {
	t.Helper()
	opt, err := chess.FEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return chess.NewGame(opt)
}

func uciAt(t *testing.T, fen string, sans ...string) []string {
	t.Helper()
	g := gameAtFEN(t, fen)
	codec := chess.UCI()
	sanCodec := chess.SAN()
	out := make([]string, 0, len(sans))
	for _, s := range sans {
		pos := g.Position()
		move, err := sanCodec.Decode(pos, s)
		if err != nil {
			t.Fatalf("SAN %q: %v", s, err)
		}
		uci, err := codec.Encode(pos, move)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, uci)
		if _, err := g.MoveText(s, sanCodec, nil); err != nil {
			t.Fatalf("apply %q: %v", s, err)
		}
	}
	return out
}

func c6PlanCoachFacts(t *testing.T) plancoach.PlanCoachFacts {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	path, err := engine.FindStockfish("")
	if err != nil {
		t.Skip("stockfish not available: ", err)
	}
	eng, err := engine.NewStockfishAnalysisEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	g := gameAtFEN(t, c6FEN)
	moves := uciAt(t, c6FEN, "c6", "Qxc6", "bxc6")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	facts, err := plancoach.BuildPlanCoachFacts(ctx, eng, res, moves)
	if err != nil {
		t.Fatal(err)
	}
	if facts.BestSAN == "" {
		t.Fatal("expected best SAN from engine")
	}
	return facts
}

func manualC6Facts(t *testing.T) plancoach.PlanCoachFacts {
	t.Helper()
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	bestMove, err := chess.SAN().Decode(pos, "Qxe5")
	if err != nil {
		t.Fatal(err)
	}
	bestUCI, err := chess.UCI().Encode(pos, bestMove)
	if err != nil {
		t.Fatal(err)
	}
	moves := uciAt(t, c6FEN, "c6", "Qxc6", "bxc6")
	ctx := context.Background()
	eng := engine.NewFakeAnalysisEngine()
	res, err := plancheck.CheckPlan(ctx, eng, gameAtFEN(t, c6FEN), moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	breakPly := 0
	res.BreakPly = &breakPly
	res.Holds = false
	res.BreakKind = "player_blunder"

	facts, err := plancoach.BuildPlanCoachFacts(ctx, eng, res, moves)
	if err != nil {
		t.Fatal(err)
	}
	facts.BestSAN = "Qxe5"
	facts.BestUCI = bestUCI
	facts.BestOrigin = bestMove.From().String()
	facts.BestDest = bestMove.To().String()
	facts.BestPiece = "queen"
	facts.BestIsCapture = true
	facts.BestCapturedPiece = "knight"
	facts.BestPV = []string{"Qxe5"}
	if facts.Punishing == nil && len(res.Plies) > 0 {
		facts.Punishing = res.Plies[0].PunishingFacts
	}
	return facts
}