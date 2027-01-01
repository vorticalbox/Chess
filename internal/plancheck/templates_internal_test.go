package plancheck

import "testing"

func TestBlackHumanMoveLabels(t *testing.T) {
	t.Parallel()
	startFEN := "rnbqkbnr/pppp1ppp/8/4p3/2B1P3/8/PPPP1PPP/RNBQK1NR b KQkq - 2 2"
	result := Result{
		HumanColor: "black",
		StartFEN:   startFEN,
		Plies: []PlyResult{
			{PlyIndex: 0, SAN: "f6", Side: "player"},
			{PlyIndex: 1, SAN: "Bd3", Side: "opponent"},
		},
	}
	verdicts, _ := RenderPlanTemplates(result)
	if len(verdicts) != 2 {
		t.Fatal(verdicts)
	}
	if verdicts[0] != "2... f6" {
		t.Fatalf("player label: %q", verdicts[0])
	}
	if verdicts[1] != "3. Bd3" {
		t.Fatalf("opponent label: %q", verdicts[1])
	}
}

func TestWhiteHumanMoveLabels(t *testing.T) {
	t.Parallel()
	startFEN := "rnbqkbnr/pppp1ppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 1 1"
	result := Result{
		HumanColor: "white",
		StartFEN:   startFEN,
		Plies: []PlyResult{
			{PlyIndex: 0, SAN: "e4", Side: "player"},
			{PlyIndex: 1, SAN: "e5", Side: "opponent"},
		},
	}
	verdicts, _ := RenderPlanTemplates(result)
	if verdicts[0] != "1. e4" || verdicts[1] != "1... e5" {
		t.Fatalf("labels %v", verdicts)
	}
}
