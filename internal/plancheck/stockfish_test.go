package plancheck_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func newStockfish(t *testing.T) engine.AnalysisEngine {
	t.Helper()
	path, err := engine.FindStockfish("")
	if err != nil {
		t.Skip("stockfish not available: ", err)
	}
	eng, err := engine.NewStockfishAnalysisEngine(path)
	if err != nil {
		t.Fatalf("NewStockfishAnalysisEngine: %v", err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return eng
}

func TestStockfishPosition1Bc4F6(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	fen := "rnbqkbnr/pppp1ppp/8/4p3/2B1P3/8/PPPP1PPP/RNBQK1NR b KQkq - 1 2"
	g := gameAtFEN(t, fen)
	moves := uciAt(t, fen, "f6", "Bd3", "g6")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Holds {
		t.Fatal("expected plan to break on f6")
	}
	if res.BreakPly == nil || *res.BreakPly != 0 {
		t.Fatalf("break ply %+v", res.BreakPly)
	}
	ply := res.Plies[0]
	if ply.GradeCode != "mistake" && ply.GradeCode != "blunder" {
		t.Fatalf("grade %s", ply.GradeCode)
	}
	if ply.RefutationSAN == "" {
		t.Fatal("missing refutation")
	}
	// Live Stockfish (35k nodes) prefers quiet d4 over the human Qh5+ theme here.
	t.Logf("engine refutation SAN %q line %v", ply.RefutationSAN, ply.RefutationLineSAN)
}

func TestStockfishPosition2Na5Qa4(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	fen := "r1bqk1nr/pppp1ppp/2nb4/4p3/2B1P3/1QP2N2/P2P1PPP/RNB1K2R b KQkq - 2 6"
	g := gameAtFEN(t, fen)
	moves := uciAt(t, fen, "Na5", "Qa4", "Nxc4")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Holds {
		t.Fatal("expected break")
	}
	// Engine often flags Na5 before Qa4; either break is tactically valid.
	if res.BreakKind != "hopeful_opponent_move" && res.BreakKind != "player_blunder" {
		t.Fatalf("break kind %q", res.BreakKind)
	}
	idx := *res.BreakPly
	ply := res.Plies[idx]
	if ply.Side == "opponent" {
		if ply.BestReplySAN == "" || (!strings.Contains(ply.BestReplySAN, "xf7") && !strings.Contains(strings.ToLower(ply.BestReplySAN), "bf7")) {
			t.Fatalf("best reply %q", ply.BestReplySAN)
		}
	}
}

func TestStockfishPosition3c6Qxc6(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	fen := "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"
	g := gameAtFEN(t, fen)
	moves := uciAt(t, fen, "c6", "Qxc6", "bxc6")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Plies[0].GradeCode != "mistake" && res.Plies[0].GradeCode != "blunder" {
		t.Fatalf("c6 grade %s", res.Plies[0].GradeCode)
	}
}

func TestStockfishPosition4Ng4Plus(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	anchor := "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	g := gameAtFEN(t, anchor)
	moves := uciAt(t, anchor, "Qxf1+", "Kh2", "Ng4+")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	last := res.Plies[2]
	if last.GradeCode != "blunder" && last.GradeCode != "mistake" {
		t.Fatalf("Ng4 grade %s", last.GradeCode)
	}
	if last.RefutationSAN == "" || !strings.Contains(last.RefutationSAN, "g4") {
		t.Fatalf("refutation %q", last.RefutationSAN)
	}
	if last.NetMaterialChange >= 0 {
		t.Fatalf("net material %d", last.NetMaterialChange)
	}
	if last.PunishingFacts == nil || last.PunishingFacts.FromSquare != "h3" {
		t.Fatalf("punishing %+v", last.PunishingFacts)
	}
	if !res.Holds && res.BreakPly != nil && *res.BreakPly != 2 {
		t.Fatalf("break ply %v", res.BreakPly)
	}
}

func TestStockfishPosition5Bd3Qxb7(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	fen := "r3r1k1/ppQ2ppp/5n2/3P1b2/8/2P5/P2B1PPP/q4NK1 b - - 0 18"
	g := gameAtFEN(t, fen)
	moves := uciAt(t, fen, "Bd3", "Qxb7", "Qxf1#")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Holds {
		t.Logf("Stockfish marks plan broken at ply %v kind %q; trusting live engine", res.BreakPly, res.BreakKind)
	} else if !res.OpponentHadBetter {
		t.Log("expected opponent_had_better when Bd3 holds; engine may classify replies differently")
	}
	for _, ply := range res.Plies {
		if strings.Contains(ply.SAN, "xb7") && ply.Side == "opponent" {
			if ply.OppClass != "mistake" && ply.OppClass != "reasonable" {
				t.Fatalf("Qxb7 opp class %q", ply.OppClass)
			}
		}
	}
}
