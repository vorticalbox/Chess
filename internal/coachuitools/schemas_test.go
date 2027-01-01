package coachuitools_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
)

func TestShowLineActionMarshalsLowercaseFrameKeys(t *testing.T) {
	t.Parallel()
	action := coachuitools.ShowLineAction{
		Type:  coachuitools.TypeShowLine,
		Moves: []string{"e4"},
		Label: "refutation",
		Frames: []engine.ReplayFrame{{
			UCI:         "e2e4",
			SAN:         "e4",
			From:        "e2",
			To:          "e4",
			FEN:         "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
			CheckSquare: "",
		}},
	}
	raw, err := json.Marshal(action)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, key := range []string{`"uci"`, `"san"`, `"from"`, `"to"`, `"fen"`, `"check_square"`} {
		if !strings.Contains(s, key) {
			t.Fatalf("marshaled JSON missing %s: %s", key, s)
		}
	}
	for _, bad := range []string{`"UCI"`, `"SAN"`, `"From"`, `"To"`, `"FEN"`, `"CheckSquare"`} {
		if strings.Contains(s, bad) {
			t.Fatalf("marshaled JSON must not contain exported key %s: %s", bad, s)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	frames, ok := decoded["frames"].([]any)
	if !ok || len(frames) != 1 {
		t.Fatalf("frames = %#v", decoded["frames"])
	}
	frame0, ok := frames[0].(map[string]any)
	if !ok {
		t.Fatalf("frame[0] = %#v", frames[0])
	}
	for _, key := range []string{"uci", "san", "from", "to", "fen", "check_square"} {
		if _, ok := frame0[key]; !ok {
			t.Fatalf("frame missing key %q: %#v", key, frame0)
		}
	}
}