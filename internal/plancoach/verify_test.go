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

func TestVerifyBetterMoveLeakMatchesPlanOutput(t *testing.T) {
	facts := manualC6Facts(t)
	leaks := []string{
		facts.BestSAN,
		facts.BestUCI,
		"capture on e5",
		"e5",
	}
	for _, text := range leaks {
		if len(plancoach.VerifyBetterMoveLeak(facts, text)) == 0 {
			t.Fatalf("VerifyBetterMoveLeak accepted %q", text)
		}
		if len(plancoach.VerifyPlanOutput(facts, plancoach.LevelNudge, text)) == 0 {
			t.Fatalf("VerifyPlanOutput accepted %q", text)
		}
	}
}

func TestVerifyPlanGroundingMatchesNg4Case(t *testing.T) {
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
	if errs := plancoach.VerifyPlanGrounding(facts, text); len(errs) > 0 {
		t.Fatalf("VerifyPlanGrounding: %v", errs)
	}
	if errs := plancoach.VerifyPlanOutput(facts, plancoach.LevelPointer, text); len(errs) > 0 {
		t.Fatalf("VerifyPlanOutput: %v", errs)
	}
}

func TestVerifyPlanChatGroundingUnionsFactSets(t *testing.T) {
	t.Parallel()
	liveFEN := c6FEN
	active := manualC6Facts(t)
	chatLine := plancoach.PlanCoachFacts{
		Holds:    true,
		PlanFENs: []string{liveFEN},
		Result: plancheck.Result{
			StartFEN: liveFEN,
			Plies: []plancheck.PlyResult{{
				SAN: "Nd7",
				UCI: "f6d7",
			}},
		},
	}
	ok := "c6 left your pawn loose; Nd7 is safer."
	if errs := plancoach.VerifyPlanChatGrounding(liveFEN, &active, &chatLine, ok); len(errs) > 0 {
		t.Fatalf("expected union pass, got %v", errs)
	}
	if errs := plancoach.VerifyPlanChatGrounding(liveFEN, &active, &chatLine, "Bb4 is interesting."); len(errs) == 0 {
		t.Fatal("expected failure for unknown SAN")
	}
}