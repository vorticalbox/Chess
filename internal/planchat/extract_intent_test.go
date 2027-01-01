package planchat

import "testing"

func TestPlayWordBoundaryDoesNotMatchPlayed(t *testing.T) {
	cases := []string{
		"I played c6",
		"the player moved",
		"playing c6 now",
	}
	for _, text := range cases {
		if hasMoveIntent(text) {
			t.Fatalf("hasMoveIntent(%q) = true, want false", text)
		}
	}
	if !hasMoveIntent("what if I play c6") {
		t.Fatal("expected play intent in present-tense phrase")
	}
	if hasMoveIntent("I played c6 to kick the queen and keep my pawns solid") {
		t.Fatal("past-tense narrative must not trigger play intent")
	}
}