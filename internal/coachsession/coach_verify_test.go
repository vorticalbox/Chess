package coachsession

import (
	"testing"
)

func TestVerifyMoveCoachAllowsFactsAndBoardSquares(t *testing.T) {
	facts := MoveCoachFacts{
		FENBefore: "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		FENAfter:  "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		PlayedSAN: "e4",
		PlayedUCI: "e2e4",
		GradeCode: "good",
	}
	if err := VerifyMoveCoach(facts, "e4 opens the center from e2."); err != nil {
		t.Fatalf("expected allow, got %v", err)
	}
}

func TestVerifyMoveCoachRejectsUnknownUCI(t *testing.T) {
	facts := MoveCoachFacts{
		FENBefore: coachStandardFEN,
		FENAfter:  coachStandardFEN,
		PlayedSAN: "e4",
		PlayedUCI: "e2e4",
		GradeCode: "good",
	}
	if err := VerifyMoveCoach(facts, "Consider playing d2d4 next."); err == nil {
		t.Fatal("expected rejection for unknown uci")
	}
}

func TestVerifyMoveCoachAllowsBestOnBlunder(t *testing.T) {
	facts := MoveCoachFacts{
		FENBefore: coachStandardFEN,
		FENAfter:  coachStandardFEN,
		PlayedSAN: "h3",
		PlayedUCI: "h2h3",
		GradeCode: "blunder",
		BestSAN:   "e4",
	}
	if err := VerifyMoveCoach(facts, "h3 is loose; e4 was much better."); err != nil {
		t.Fatalf("best san should be allowed on blunder: %v", err)
	}
}

func TestVerifyMoveCoachRejectsVacantSquare(t *testing.T) {
	facts := MoveCoachFacts{
		FENBefore: coachStandardFEN,
		FENAfter:  "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		PlayedSAN: "e4",
		PlayedUCI: "e2e4",
		GradeCode: "good",
	}
	if err := VerifyMoveCoach(facts, "Consider the empty h6 square."); err == nil {
		t.Fatal("expected rejection for vacant square")
	}
}

const coachStandardFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"