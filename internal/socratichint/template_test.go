package socratichint_test

import (
	"testing"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/socratichint"
)

func TestRenderHintTemplate_passesVerify(t *testing.T) {
	t.Parallel()
	eng := engine.NewFakeAnalysisEngine()
	defer eng.Close()
	fens := []string{fixtureFEN1, fixtureFEN2, fixtureFEN3, fixtureFEN4, fixtureFEN5}
	for _, fen := range fens {
		pos, err := chess.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		data, err := socratichint.ComputeSocraticHintData(t.Context(), eng, pos, nil, 0)
		if err != nil {
			t.Fatalf("%s: %v", fen, err)
		}
		for level := socratichint.Level1; level <= socratichint.Level3; level++ {
			text := socratichint.RenderHintTemplate(data, level)
			if errs := socratichint.VerifySocraticHint(data, pos, text); len(errs) > 0 {
				t.Fatalf("fen %s level %d template %q: %v", fen, level, text, errs)
			}
		}
	}
}