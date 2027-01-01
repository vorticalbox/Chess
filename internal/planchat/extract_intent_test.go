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

func TestExplicitMoveOnlyMessage(t *testing.T) {
	if !isExplicitMoveOnlyMessage("Nf3, Nf6, Ng1") {
		t.Fatal("comma-separated SAN list should count as explicit moves")
	}
	for _, text := range []string{
		"their knight on f6 is strong",
		"c6 looks solid",
		"e4 is a common opening",
		"why did that break?",
	} {
		if isExplicitMoveOnlyMessage(text) {
			t.Fatalf("isExplicitMoveOnlyMessage(%q) = true, want false", text)
		}
	}
}