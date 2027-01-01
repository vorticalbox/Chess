package plancoach_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestVerifyPlanOutputAcceptsGroundedNg4Prose(t *testing.T) {
	t.Parallel()
	wasLast := true
	fen := "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	facts := plancoach.PlanCoachFacts{
		BreakPlayerSAN: "Ng4+",
		TroublePiece:   "knight",
		TroubleTo:      "g4",
		BreakPly:       2,
		PlanFENs:       []string{fen, fen, fen},
		Result: plancheck.Result{
			StartFEN: fen,
			Plies: []plancheck.PlyResult{{
				PlyIndex: 2,
				SAN:      "Ng4+",
				UCI:      "f6g4",
				Side:     "player",
				PunishingFacts: &plancheck.PunishingFacts{
					Piece:         "P",
					FromSquare:    "h3",
					ToSquare:      "g4",
					IsCapture:     true,
					CapturedPiece: "N",
					WasLastToMove: &wasLast,
				},
				RefutationSAN: "hxg4",
			}},
		},
	}
	text := "Your knight on g4 is loose — their pawn on h3 can snap it off."
	if errs := plancoach.VerifyPlanOutput(facts, plancoach.LevelPointer, text); len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestVerifyPlanOutputRejectsC6Leaks(t *testing.T) {
	facts := manualC6Facts(t)

	leaks := []string{
		facts.BestSAN,
		facts.BestUCI,
		"take the knight on e5 with your queen",
		"your queen to e5",
		"capture on e5",
		"e5",
	}
	for _, level := range []plancoach.Level{plancoach.LevelNudge, plancoach.LevelPointer} {
		for _, text := range leaks {
			errs := plancoach.VerifyPlanOutput(facts, level, text)
			if len(errs) == 0 {
				t.Fatalf("%s accepted leak %q", level, text)
			}
		}
	}
}

func TestVerifyPlanOutputAllowsTroubleMoveAtNudge(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	text := "Pushing to c6 walks into trouble before your queen trade works."
	if errs := plancoach.VerifyPlanOutput(facts, plancoach.LevelNudge, text); len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
}

func TestVerifyPlanOutputAnswerAllowsBestMove(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	text := "Skip c6 — " + facts.BestSAN + " wins the knight on e5."
	if errs := plancoach.VerifyPlanOutput(facts, plancoach.LevelAnswer, text); len(errs) > 0 {
		t.Fatalf("unexpected: %v", errs)
	}
}