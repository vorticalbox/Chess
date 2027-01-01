package plancheck_test

import (
	"testing"

	"github.com/corentings/chess/v3"
)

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
