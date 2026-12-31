package engine

import (
	"context"
	"testing"
	"time"

	"github.com/corentings/chess/v3"
)

func TestStockfishEvaluateBoardTerminalStatus(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	assertEvaluateBoardTerminalCases(t, engine, 1000)
}

func TestStockfishEvaluateBoardTerminalStatusIntegration(t *testing.T) {
	engine := openIntegrationAnalysisEngine(t)
	assertEvaluateBoardTerminalCases(t, engine, 4000)
}

func assertEvaluateBoardTerminalCases(t *testing.T, engine AnalysisEngine, nodes int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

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
			if pos.Outcome() == chess.NoOutcome {
				t.Fatalf("fixture %s is not terminal: outcome=%v method=%v", tc.fen, pos.Outcome(), pos.Method())
			}

			eval, err := engine.EvaluateBoard(ctx, pos, nodes)
			if err != nil {
				t.Fatalf("EvaluateBoard: %v", err)
			}
			if pos.FEN() != before {
				t.Fatal("EvaluateBoard mutated caller position")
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
				t.Fatal("terminal EvaluateBoard missing White-POV packed score")
			}
		})
	}

	start := chess.StartingPosition()
	before := start.FEN()
	eval, err := engine.EvaluateBoard(ctx, start, nodes)
	if err != nil {
		t.Fatalf("EvaluateBoard start: %v", err)
	}
	if start.FEN() != before {
		t.Fatal("EvaluateBoard mutated starting position")
	}
	if eval.Terminal {
		t.Fatal("starting position reported terminal")
	}
	if eval.Score.CP == nil && eval.Score.Mate == nil {
		t.Fatal("non-terminal EvaluateBoard missing White-POV score")
	}
}
