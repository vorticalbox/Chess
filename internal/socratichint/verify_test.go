package socratichint_test

import (
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/socratichint"
)

func mustHintData(t *testing.T, fen string, lines []fakeLine) socratichint.HintData {
	t.Helper()
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	data := socratichint.HintData{
		FEN:         fen,
		Turn:        pos.Turn(),
		DestSquares: map[string]struct{}{"e5": {}},
		MovedPieces: map[string]struct{}{"queen": {}},
		SANBlocked:  map[string]struct{}{"Qxe5": {}, "Qxe5+": {}},
		UCIBlocked:  map[string]struct{}{"d8e7e5": {}},
	}
	for _, fl := range lines {
		data.Candidates = append(data.Candidates, socratichint.HintCandidate{
			SANVariants: []string{fl.san},
			UCI:         fl.uci,
			DestSquare:  fl.dest,
			PieceName:   fl.piece,
		})
		data.DestSquares[fl.dest] = struct{}{}
		data.MovedPieces[fl.piece] = struct{}{}
		data.SANBlocked[fl.san] = struct{}{}
		data.UCIBlocked[fl.uci] = struct{}{}
	}
	return data
}

type fakeLine struct {
	san, uci, dest, piece string
}

func TestVerifySocraticHint_destinationAndSAN(t *testing.T) {
	t.Parallel()
	fen := fixtureFEN3
	pos, _ := chess.ParseFEN(fen)
	data := mustHintData(t, fen, []fakeLine{{san: "Qxe5", uci: "d8e7e5", dest: "e5", piece: "queen"}})

	cases := []struct {
		text    string
		wantErr bool
		substr  string
	}{
		{"Is their knight on e5 defended?", true, "e5"},
		{"Think about moving your queen to e5.", true, "e5"},
		{"Qxe5 looks tempting.", true, "Qxe5"},
		{"Is any of their pieces sitting undefended right now?", false, ""},
		{"Think about what their queen and bishop are both pointing at.", false, ""},
		{"put your queen in front of your king", true, "descriptive"},
		{"you should castle kingside soon", true, "castle"},
		{"move your queen to safety", true, "move your"},
	}
	for _, tc := range cases {
		errs := socratichint.VerifySocraticHint(data, pos, tc.text)
		if tc.wantErr {
			if len(errs) == 0 {
				t.Fatalf("want errors for %q", tc.text)
			}
			if tc.substr != "" && !strings.Contains(strings.Join(errs, " "), tc.substr) {
				t.Fatalf("errors %v for %q", errs, tc.text)
			}
		} else if len(errs) > 0 {
			t.Fatalf("unexpected errors %v for %q", errs, tc.text)
		}
	}
}

func TestVerifySocraticHint_sentenceCount(t *testing.T) {
	t.Parallel()
	data := mustHintData(t, fixtureFEN1, nil)
	pos, _ := chess.ParseFEN(fixtureFEN1)
	if errs := socratichint.VerifySocraticHint(data, pos, ""); len(errs) == 0 {
		t.Fatal("empty should fail")
	}
	long := "One? Two? Three?"
	if errs := socratichint.VerifySocraticHint(data, pos, long); len(errs) == 0 {
		t.Fatal("three sentences should fail")
	}
	if errs := socratichint.VerifySocraticHint(data, pos, "What matters most here?"); len(errs) > 0 {
		t.Fatalf("single question failed: %v", errs)
	}
}