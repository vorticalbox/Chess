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

func containsBxf7(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "bxf7") || strings.Contains(s, "xf7+") || strings.Contains(s, "xf7")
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
	// Live Stockfish (35k nodes) refutes with d4, not the human Qh5+ theme.
	if ply.RefutationSAN != "d4" {
		t.Fatalf("refutation SAN %q, want d4 per live engine", ply.RefutationSAN)
	}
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
		t.Fatal("expected break on Na5")
	}
	if res.BreakPly == nil || *res.BreakPly != 0 {
		t.Fatalf("break ply %+v, want 0 (Na5 blunder)", res.BreakPly)
	}
	if res.BreakKind != "player_blunder" {
		t.Fatalf("break kind %q", res.BreakKind)
	}
	ply := res.Plies[0]
	if ply.GradeCode != "blunder" && ply.GradeCode != "mistake" {
		t.Fatalf("Na5 grade %s", ply.GradeCode)
	}
	if !containsBxf7(ply.RefutationSAN) && !containsBxf7(strings.Join(ply.RefutationLineSAN, " ")) {
		t.Fatalf("missing Bxf7+ refutation, got %q line %v", ply.RefutationSAN, ply.RefutationLineSAN)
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

func TestStockfishPosition4Ng4PlusBareFEN(t *testing.T) {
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
	if last.RefutationSAN == "" || !strings.Contains(last.RefutationSAN, "xg4") {
		t.Fatalf("refutation %q", last.RefutationSAN)
	}
	if last.PunishingFacts == nil || last.PunishingFacts.FromSquare != "h3" {
		t.Fatalf("punishing %+v", last.PunishingFacts)
	}
	if last.PunishingFacts.WasLastToMove == nil {
		t.Fatal("bare FEN with prior plan plies should set was_last_to_move false after Kh2")
	}
	if *last.PunishingFacts.WasLastToMove {
		t.Fatal("h3 pawn was not the last mover after Kh2")
	}
}

func TestStockfishPosition4Ng4PlusWithHistory(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	const beforeH3 = "r3r1k1/ppQ2ppp/5n2/3P4/8/3Pb3/P2B1PPP/q4NK1 w - - 0 19"
	g, err := plancheck.NewGameFromFENHistory(beforeH3, []string{"h2h3"})
	if err != nil {
		t.Fatal(err)
	}
	anchor := g.Position().FEN()
	moves := uciAt(t, anchor, "Qxf1+", "Kh2", "Ng4+")
	res, err := plancheck.CheckPlan(ctx, eng, g, moves, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	last := res.Plies[2]
	if last.PunishingFacts == nil || last.PunishingFacts.WasLastToMove == nil {
		t.Fatalf("with mainline+h2h3 history want was_last_to_move set, got %+v", last.PunishingFacts)
	}
	if *last.PunishingFacts.WasLastToMove {
		t.Fatal("last mover before Ng4+ is Kh2 on h2, not the h3 pawn")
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
		t.Fatalf("holds=false break=%v kind=%q", res.BreakPly, res.BreakKind)
	}
	if !res.OpponentHadBetter {
		t.Fatal("expected opponent_had_better")
	}
	var qxb7 *plancheck.PlyResult
	for i := range res.Plies {
		if res.Plies[i].Side == "opponent" && strings.Contains(res.Plies[i].SAN, "xb7") {
			qxb7 = &res.Plies[i]
			break
		}
	}
	if qxb7 == nil || qxb7.OppClass != "mistake" {
		t.Fatalf("Qxb7 opponent ply %+v", qxb7)
	}
	last := res.Plies[len(res.Plies)-1]
	if !strings.Contains(last.SAN, "xf1") || !strings.Contains(last.SAN, "#") {
		t.Fatalf("last ply SAN %q, want Qxf1#", last.SAN)
	}
	if last.GradeCode != "best" {
		t.Fatalf("Qxf1# grade %s, want best against hopeful Qxb7", last.GradeCode)
	}
}
