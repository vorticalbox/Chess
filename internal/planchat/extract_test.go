package planchat_test

import (
	"testing"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/planchat"
)

const c6FEN = "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"

func posAtFEN(t *testing.T, fen string) *chess.Position {
	t.Helper()
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return pos
}

func TestExtractNonePastTenseNarrativeC6(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	text := "I played c6 to kick the queen and keep my pawns solid"
	res := planchat.ExtractChatMoves(pos, text)
	if res.Kind != planchat.ExtractNone {
		t.Fatalf("kind = %q, want none; uci=%v token=%q", res.Kind, res.UCIMoves, res.Token)
	}
}

func TestExtractNoneConceptual(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	res := planchat.ExtractChatMoves(pos, "why did that break?")
	if res.Kind != planchat.ExtractNone {
		t.Fatalf("kind = %q, want none", res.Kind)
	}
}

func TestExtractNoneRevealInsteadPhrases(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	for _, text := range []string{
		"What should I play instead?",
		"Okay, what should I play instead?",
	} {
		res := planchat.ExtractChatMoves(pos, text)
		if res.Kind != planchat.ExtractNone {
			t.Fatalf("text %q: kind = %q, want none", text, res.Kind)
		}
	}
}

func TestExtractNoneConceptualSquareMentions(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	for _, text := range []string{
		"their knight on f6 is strong",
		"c6 looks solid",
	} {
		res := planchat.ExtractChatMoves(pos, text)
		if res.Kind != planchat.ExtractNone {
			t.Fatalf("text %q: kind = %q, want none; uci=%v token=%q", text, res.Kind, res.UCIMoves, res.Token)
		}
	}
	start := posAtFEN(t, chess.StartingPosition().FEN())
	res := planchat.ExtractChatMoves(start, "e4 is a common opening")
	if res.Kind != planchat.ExtractNone {
		t.Fatalf("kind = %q, want none; uci=%v", res.Kind, res.UCIMoves)
	}
}

func TestExtractLineKeepsRepeatedSANTokens(t *testing.T) {
	pos := posAtFEN(t, chess.StartingPosition().FEN())
	res := planchat.ExtractChatMoves(pos, "What if I play Nf3, Nf6, Ng1, Ng8, Nf3?")
	if res.Kind != planchat.ExtractLine {
		t.Fatalf("kind = %q, want line; token=%q", res.Kind, res.Token)
	}
	if len(res.UCIMoves) != 5 {
		t.Fatalf("plies = %d, want 5: %v", len(res.UCIMoves), res.UCIMoves)
	}
	want := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3"}
	for i := range want {
		if res.UCIMoves[i] != want[i] {
			t.Fatalf("uci[%d] = %q, want %q (full %v)", i, res.UCIMoves[i], want[i], res.UCIMoves)
		}
	}
}

func TestExtractLineQxe5(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	res := planchat.ExtractChatMoves(pos, "What about Qxe5 instead?")
	if res.Kind != planchat.ExtractLine {
		t.Fatalf("kind = %q, want line; token=%q", res.Kind, res.Token)
	}
	if len(res.UCIMoves) != 1 {
		t.Fatalf("uci moves = %v, want 1 ply", res.UCIMoves)
	}
	want, err := chess.UCI().Encode(pos, mustSAN(pos, "Qxe5"))
	if err != nil {
		t.Fatal(err)
	}
	if res.UCIMoves[0] != want {
		t.Fatalf("uci = %q, want %q", res.UCIMoves[0], want)
	}
}

func TestExtractLineMultiPly(t *testing.T) {
	// Openspec plan-line position (black to move); Ng4+ is the legal third ply after Qxf1+ Kh2.
	const fen = "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	pos := posAtFEN(t, fen)
	res := planchat.ExtractChatMoves(pos, "What if I play Qxf1+, Kh2, Ng4+?")
	if res.Kind != planchat.ExtractLine {
		t.Fatalf("kind = %q, want line", res.Kind)
	}
	if len(res.UCIMoves) != 3 {
		t.Fatalf("plies = %d, want 3: %v", len(res.UCIMoves), res.UCIMoves)
	}
}

func TestExtractAmbiguousVagueKnight(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	for _, text := range []string{
		"What if I move my knight?",
		"What if I move my knight to attack?",
	} {
		res := planchat.ExtractChatMoves(pos, text)
		if res.Kind != planchat.ExtractAmbiguous {
			t.Fatalf("text %q: kind = %q, want ambiguous", text, res.Kind)
		}
	}
}

func TestExtractAmbiguousPushPawn(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	res := planchat.ExtractChatMoves(pos, "What if I push a pawn?")
	if res.Kind != planchat.ExtractAmbiguous {
		t.Fatalf("kind = %q, want ambiguous", res.Kind)
	}
}

func TestExtractAmbiguousRd8AfterPartialLine(t *testing.T) {
	const fen = "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	pos := posAtFEN(t, fen)
	res := planchat.ExtractChatMoves(pos, "What if I play Qxf1+, Kh2, Rd8?")
	if res.Kind != planchat.ExtractAmbiguous {
		t.Fatalf("kind = %q, want ambiguous (Rd8 is not unique after Qxf1+ Kh2)", res.Kind)
	}
}

func TestExtractAmbiguousDoubleRook(t *testing.T) {
	// White: rooks c1 and h1 can both reach d1.
	fen := "4r1k1/8/8/8/8/8/8/2R2RK1 w - - 0 1"
	pos := posAtFEN(t, fen)
	res := planchat.ExtractChatMoves(pos, "What about Rd1?")
	if res.Kind != planchat.ExtractAmbiguous {
		t.Fatalf("kind = %q, want ambiguous on %s", res.Kind, fen)
	}
}

func TestExtractIllegalUCI(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	res := planchat.ExtractChatMoves(pos, "What about e2e5 instead?")
	if res.Kind != planchat.ExtractIllegal {
		t.Fatalf("kind = %q, want illegal", res.Kind)
	}
	if res.Token == "" {
		t.Fatal("expected illegal token")
	}
}

func TestCallerPositionUnmutated(t *testing.T) {
	pos := posAtFEN(t, c6FEN)
	before := pos.FEN()
	_ = planchat.ExtractChatMoves(pos, "What about Qxe5 instead?")
	if pos.FEN() != before {
		t.Fatalf("position mutated: before %q after %q", before, pos.FEN())
	}
}

func mustSAN(pos *chess.Position, san string) chess.Move {
	m, err := chess.SAN().Decode(pos, san)
	if err != nil {
		panic(err)
	}
	return m
}