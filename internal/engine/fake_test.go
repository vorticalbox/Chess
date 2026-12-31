package engine

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/corentings/chess/v3"
)

func TestFakeEnginesImplementFullInterfaces(t *testing.T) {
	var analysis AnalysisEngine = NewFakeAnalysisEngine()
	var opponent OpponentEngine = NewFakeOpponentEngine()
	if analysis.Name() != "FakeAnalysisEngine" {
		t.Fatalf("analysis name = %q", analysis.Name())
	}
	if err := opponent.Configure(context.Background(), OpponentConfig{Preset: "club", Elo: 1450}); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if err := analysis.Close(); err != nil {
		t.Fatalf("analysis Close: %v", err)
	}
	if err := opponent.Close(); err != nil {
		t.Fatalf("opponent Close: %v", err)
	}
}

func TestFakeAnalysisEngineDeterministicLegalLines(t *testing.T) {
	engine := NewFakeAnalysisEngine()
	t.Cleanup(func() { _ = engine.Close() })

	pos := chess.StartingPosition()
	before := pos.FEN()
	ctx := context.Background()

	first, err := engine.TopMoves(ctx, pos, 3, 35000)
	if err != nil {
		t.Fatalf("TopMoves: %v", err)
	}
	second, err := engine.TopMoves(ctx, pos, 3, 35000)
	if err != nil {
		t.Fatalf("TopMoves repeat: %v", err)
	}
	if len(first) != 3 {
		t.Fatalf("TopMoves len = %d, want 3", len(first))
	}
	if pos.FEN() != before {
		t.Fatalf("TopMoves mutated caller position: %s -> %s", before, pos.FEN())
	}
	for i := range first {
		assertEngineLineEqual(t, first[i], second[i])
		assertLegalPV(t, pos, first[i])
		if first[i].Bound != BoundExact {
			t.Fatalf("line %d bound = %q", i, first[i].Bound)
		}
		if first[i].Score.CP == nil || first[i].ScoreWhite.CP == nil {
			t.Fatalf("line %d missing canned CP score", i)
		}
	}

	move := mustLegalMove(t, pos, first[0].PV[0])
	line, err := engine.EvaluateMove(ctx, pos, &move, 35000)
	if err != nil {
		t.Fatalf("EvaluateMove: %v", err)
	}
	if pos.FEN() != before {
		t.Fatalf("EvaluateMove mutated caller position")
	}
	if len(line.PV) == 0 || line.PV[0] != first[0].PV[0] {
		t.Fatalf("EvaluateMove PV = %v, want first top move %s", line.PV, first[0].PV[0])
	}
}

func TestFakeAnalysisEngineRejectsIllegalMove(t *testing.T) {
	engine := NewFakeAnalysisEngine()
	t.Cleanup(func() { _ = engine.Close() })

	pos := chess.StartingPosition()
	before := pos.FEN()
	illegal := chess.NewMove(chess.E2, chess.E5)
	_, err := engine.EvaluateMove(context.Background(), pos, &illegal, 1000)
	if err == nil {
		t.Fatal("EvaluateMove accepted illegal e2e5")
	}
	if !strings.Contains(err.Error(), "illegal move") {
		t.Fatalf("illegal move error = %v", err)
	}
	if pos.FEN() != before {
		t.Fatalf("illegal EvaluateMove mutated caller position")
	}
}

func TestFakeEvaluateBoardTerminalStatus(t *testing.T) {
	engine := NewFakeAnalysisEngine()
	t.Cleanup(func() { _ = engine.Close() })
	ctx := context.Background()

	cases := []struct {
		name    string
		fen     string
		outcome chess.Outcome
		method  chess.Method
	}{
		{
			name:    "checkmate",
			fen:     "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3",
			outcome: chess.BlackWon,
			method:  chess.Checkmate,
		},
		{
			name:    "stalemate",
			fen:     "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1",
			outcome: chess.Draw,
			method:  chess.Stalemate,
		},
		{
			name:    "insufficient material",
			fen:     "8/8/8/4k3/8/8/8/4K3 w - - 0 1",
			outcome: chess.Draw,
			method:  chess.NoMethod,
		},
		{
			name:    "seventy-five move",
			fen:     "8/8/8/4k3/8/8/4K3/7R w - - 150 80",
			outcome: chess.Draw,
			method:  chess.NoMethod,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pos := mustParseFEN(t, tc.fen)
			before := pos.FEN()
			eval, err := engine.EvaluateBoard(ctx, pos, 35000)
			if err != nil {
				t.Fatalf("EvaluateBoard: %v", err)
			}
			if pos.FEN() != before {
				t.Fatalf("EvaluateBoard mutated caller position")
			}
			if !eval.Terminal {
				t.Fatal("Terminal = false, want true")
			}
			if eval.Outcome != tc.outcome {
				t.Fatalf("Outcome = %v, want %v", eval.Outcome, tc.outcome)
			}
			if eval.Method != tc.method {
				t.Fatalf("Method = %v, want %v", eval.Method, tc.method)
			}
			if eval.Score.CP == nil && eval.Score.Mate == nil {
				t.Fatal("terminal EvaluateBoard missing packed score")
			}
		})
	}

	start := chess.StartingPosition()
	eval, err := engine.EvaluateBoard(ctx, start, 35000)
	if err != nil {
		t.Fatalf("EvaluateBoard start: %v", err)
	}
	if eval.Terminal {
		t.Fatal("starting position reported terminal")
	}
}

func TestFakeNullMoveThreatGuards(t *testing.T) {
	engine := NewFakeAnalysisEngine()
	t.Cleanup(func() { _ = engine.Close() })
	ctx := context.Background()

	inCheck := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	before := inCheck.FEN()
	line, err := engine.NullMoveThreat(ctx, inCheck, 25000)
	if err != nil {
		t.Fatalf("NullMoveThreat in check: %v", err)
	}
	if line != nil {
		t.Fatalf("NullMoveThreat in check = %+v, want nil", line)
	}
	if inCheck.FEN() != before {
		t.Fatal("NullMoveThreat mutated in-check caller position")
	}

	start := chess.StartingPosition()
	before = start.FEN()
	threat, err := engine.NullMoveThreat(ctx, start, 25000)
	if err != nil {
		t.Fatalf("NullMoveThreat start: %v", err)
	}
	if threat == nil {
		t.Fatal("NullMoveThreat start returned nil")
	}
	if start.FEN() != before {
		t.Fatal("NullMoveThreat mutated starting position")
	}
	flipped := start.Update(chess.NewNullMove())
	assertLegalPV(t, flipped, *threat)

	mated := mustParseFEN(t, "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3")
	line, err = engine.NullMoveThreat(ctx, mated, 25000)
	if err != nil {
		t.Fatalf("NullMoveThreat checkmate: %v", err)
	}
	if line != nil {
		t.Fatal("NullMoveThreat on checkmate should return nil, nil")
	}
}

func TestFakeNullMoveThreatInvalidFlippedPosition(t *testing.T) {
	engine := NewFakeAnalysisEngine()
	t.Cleanup(func() { _ = engine.Close() })

	pos := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	flipped := pos.Update(chess.NewNullMove())
	if fakeFlippedPositionValid(flipped) {
		t.Fatal("flipped in-check position should be invalid")
	}

	line, err := engine.NullMoveThreat(context.Background(), pos, 25000)
	if err != nil {
		t.Fatalf("NullMoveThreat: %v", err)
	}
	if line != nil {
		t.Fatal("invalid flipped / in-check NullMoveThreat should return nil, nil")
	}

	start := chess.StartingPosition()
	if !fakeFlippedPositionValid(start.Update(chess.NewNullMove())) {
		t.Fatal("starting position null-move flip should be valid")
	}
}

func TestFakeOpponentEnginePlaysLegalDeterministicMove(t *testing.T) {
	engine := NewFakeOpponentEngine()
	t.Cleanup(func() { _ = engine.Close() })
	ctx := context.Background()

	if err := engine.Configure(ctx, OpponentConfig{Preset: "beginner", Elo: 800}); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	pos := chess.StartingPosition()
	before := pos.FEN()
	first, err := engine.PlayMove(ctx, pos, nil)
	if err != nil {
		t.Fatalf("PlayMove: %v", err)
	}
	second, err := engine.PlayMove(ctx, pos, nil)
	if err != nil {
		t.Fatalf("PlayMove repeat: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("PlayMove mutated caller position")
	}
	if first.Move == nil || second.Move == nil {
		t.Fatal("PlayMove returned nil move")
	}
	if !pos.IsLegal(*first.Move) {
		t.Fatalf("PlayMove returned illegal move %v", first.Move)
	}
	if first.Move.From() != second.Move.From() || first.Move.To() != second.Move.To() {
		t.Fatal("PlayMove was not deterministic")
	}
	if first.ScoreWhite == nil {
		t.Fatal("PlayMove missing ScoreWhite")
	}

	custom := OpponentConfig{Preset: "casual", Elo: 1100, MultiPV: 1}
	third, err := engine.PlayMove(ctx, pos, &custom)
	if err != nil {
		t.Fatalf("PlayMove custom cfg: %v", err)
	}
	if third.Move == nil || !pos.IsLegal(*third.Move) {
		t.Fatal("custom PlayMove returned illegal move")
	}
}

func TestFakeEnginesReturnErrEngineClosed(t *testing.T) {
	analysis := NewFakeAnalysisEngine()
	opponent := NewFakeOpponentEngine()
	ctx := context.Background()
	pos := chess.StartingPosition()
	move := mustLegalMove(t, pos, "e2e4")

	if err := analysis.Close(); err != nil {
		t.Fatalf("analysis Close: %v", err)
	}
	if err := analysis.Close(); err != nil {
		t.Fatalf("analysis second Close: %v", err)
	}
	if err := opponent.Close(); err != nil {
		t.Fatalf("opponent Close: %v", err)
	}
	if err := opponent.Close(); err != nil {
		t.Fatalf("opponent second Close: %v", err)
	}

	if _, err := analysis.TopMoves(ctx, pos, 1, 1); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("TopMoves after close = %v", err)
	}
	if _, err := analysis.EvaluateMove(ctx, pos, &move, 1); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("EvaluateMove after close = %v", err)
	}
	if _, err := analysis.EvaluateBoard(ctx, pos, 1); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("EvaluateBoard after close = %v", err)
	}
	if _, err := analysis.NullMoveThreat(ctx, pos, 1); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("NullMoveThreat after close = %v", err)
	}
	if err := opponent.Configure(ctx, OpponentConfig{Preset: "max"}); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Configure after close = %v", err)
	}
	if _, err := opponent.PlayMove(ctx, pos, nil); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("PlayMove after close = %v", err)
	}
}

func TestFakeEnginesHonorCanceledContext(t *testing.T) {
	analysis := NewFakeAnalysisEngine()
	opponent := NewFakeOpponentEngine()
	t.Cleanup(func() {
		_ = analysis.Close()
		_ = opponent.Close()
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pos := chess.StartingPosition()
	move := mustLegalMove(t, pos, "e2e4")

	if _, err := analysis.TopMoves(ctx, pos, 1, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("TopMoves canceled = %v", err)
	}
	if _, err := analysis.EvaluateMove(ctx, pos, &move, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("EvaluateMove canceled = %v", err)
	}
	if err := opponent.Configure(ctx, OpponentConfig{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Configure canceled = %v", err)
	}
	if _, err := opponent.PlayMove(ctx, pos, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("PlayMove canceled = %v", err)
	}
}

func TestFakeEnginesConcurrentRace(t *testing.T) {
	analysis := NewFakeAnalysisEngine()
	opponent := NewFakeOpponentEngine()
	t.Cleanup(func() {
		_ = analysis.Close()
		_ = opponent.Close()
	})
	if err := opponent.Configure(context.Background(), OpponentConfig{Preset: "club"}); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	pos := chess.StartingPosition()
	before := pos.FEN()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := analysis.TopMoves(context.Background(), pos, 2, 100); err != nil {
				t.Errorf("TopMoves: %v", err)
			}
			if _, err := analysis.EvaluateBoard(context.Background(), pos, 100); err != nil {
				t.Errorf("EvaluateBoard: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := opponent.PlayMove(context.Background(), pos, nil); err != nil {
				t.Errorf("PlayMove: %v", err)
			}
		}()
	}
	wg.Wait()
	if pos.FEN() != before {
		t.Fatal("concurrent fake engine calls mutated caller position")
	}
}

func TestFakeEngineSourcesDoNotSpawnSubprocess(t *testing.T) {
	for _, name := range []string{"fake_analysis.go", "fake_opponent.go"} {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(src)
		for _, banned := range []string{"os/exec", "exec.Command", "FindStockfish"} {
			if strings.Contains(text, banned) {
				t.Fatalf("%s contains %q", name, banned)
			}
		}
	}
}

func mustParseFEN(t *testing.T, fen string) *chess.Position {
	t.Helper()
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		t.Fatalf("ParseFEN(%q): %v", fen, err)
	}
	return pos
}

func mustLegalMove(t *testing.T, pos *chess.Position, uci string) chess.Move {
	t.Helper()
	move, err := chess.UCI().Decode(pos, uci)
	if err != nil {
		t.Fatalf("decode %s: %v", uci, err)
	}
	return move
}

func assertLegalPV(t *testing.T, pos *chess.Position, line EngineLine) {
	t.Helper()
	if len(line.PV) == 0 {
		t.Fatal("empty PV")
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	for _, uci := range line.PV {
		move, err := chess.UCI().Decode(clone, uci)
		if err != nil {
			t.Fatalf("PV move %s illegal: %v", uci, err)
		}
		clone = clone.Update(move)
	}
}

func assertEngineLineEqual(t *testing.T, got, want EngineLine) {
	t.Helper()
	if got.Depth != want.Depth || got.Nodes != want.Nodes || got.Bound != want.Bound {
		t.Fatalf("line metadata got %+v want %+v", got, want)
	}
	if strings.Join(got.PV, " ") != strings.Join(want.PV, " ") {
		t.Fatalf("PV got %v want %v", got.PV, want.PV)
	}
	if strings.Join(got.SAN, " ") != strings.Join(want.SAN, " ") {
		t.Fatalf("SAN got %v want %v", got.SAN, want.SAN)
	}
	if !packedEqual(got.Score, want.Score) || !packedEqual(got.ScoreWhite, want.ScoreWhite) {
		t.Fatalf("scores got %+v/%+v want %+v/%+v", got.Score, got.ScoreWhite, want.Score, want.ScoreWhite)
	}
}

func packedEqual(a, b PackedScore) bool {
	switch {
	case a.CP != nil && b.CP != nil:
		return *a.CP == *b.CP && a.Mate == nil && b.Mate == nil
	case a.Mate != nil && b.Mate != nil:
		return *a.Mate == *b.Mate && a.CP == nil && b.CP == nil
	default:
		return a.CP == nil && a.Mate == nil && b.CP == nil && b.Mate == nil
	}
}
