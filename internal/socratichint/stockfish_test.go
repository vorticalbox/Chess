package socratichint_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/socratichint"
)

func newStockfish(t *testing.T) engine.AnalysisEngine {
	t.Helper()
	explicit := os.Getenv("STOCKFISH")
	path, err := engine.FindStockfish(explicit)
	if err != nil {
		t.Skip("stockfish not available:", err)
	}
	eng, err := engine.NewStockfishAnalysisEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return eng
}

func TestStockfishHintTemplatesFivePositions(t *testing.T) {
	eng := newStockfish(t)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()

	fens := []string{fixtureFEN1, fixtureFEN2, fixtureFEN3, fixtureFEN4, fixtureFEN5}
	for _, fen := range fens {
		pos, err := chess.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		data, err := socratichint.ComputeSocraticHintData(ctx, eng, pos, nil, 0)
		if err != nil {
			t.Fatalf("%s: %v", fen, err)
		}
		if len(data.Candidates) == 0 {
			t.Fatalf("%s: no top moves", fen)
		}
		for level := socratichint.Level1; level <= socratichint.Level3; level++ {
			text := socratichint.RenderHintTemplate(data, level)
			if errs := socratichint.VerifySocraticHint(data, pos, text); len(errs) > 0 {
				t.Fatalf("fen %s level %d: %v text=%q", fen, level, errs, text)
			}
			lower := strings.ToLower(text)
			for san := range data.SANBlocked {
				if san != "" && strings.Contains(text, san) {
					t.Fatalf("template contains SAN %q", san)
				}
			}
			for sq := range data.DestSquares {
				if strings.Contains(lower, sq) {
					t.Fatalf("template contains dest square %q in %q", sq, text)
				}
			}
		}
	}
}