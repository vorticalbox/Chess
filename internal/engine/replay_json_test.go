package engine_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/engine"
)

func TestReplayFrameMarshalsLowercaseJSONKeys(t *testing.T) {
	t.Parallel()
	frame := engine.ReplayFrame{
		UCI:         "e2e4",
		SAN:         "e4",
		From:        "e2",
		To:          "e4",
		FEN:         "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		CheckSquare: "e8",
	}
	raw, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, key := range []string{`"uci"`, `"san"`, `"from"`, `"to"`, `"fen"`, `"check_square"`} {
		if !strings.Contains(s, key) {
			t.Fatalf("missing %s in %s", key, s)
		}
	}
	for _, bad := range []string{`"UCI"`, `"SAN"`, `"From"`, `"To"`, `"FEN"`, `"CheckSquare"`} {
		if strings.Contains(s, bad) {
			t.Fatalf("unexpected exported key %s in %s", bad, s)
		}
	}
}