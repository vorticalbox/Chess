package planchat_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestVerifyPlanChatOutputDualFactGrounding(t *testing.T) {
	t.Parallel()
	liveFEN := c6FEN
	active := manualC6Facts(t)
	chatLine := plancoach.PlanCoachFacts{
		Holds:      true,
		PlanFENs:   []string{liveFEN},
		BreakPly:   -1,
		BestSAN:    "Nd7",
		BestUCI:    "f6d7",
		BestOrigin: "f6",
		BestDest:   "d7",
		Result: plancheck.Result{
			StartFEN: liveFEN,
			Plies: []plancheck.PlyResult{{
				SAN: "Nd7",
				UCI: "f6d7",
			}},
		},
	}
	activePtr := &active
	chatPtr := &chatLine

	ok := "Your pawn on c6 is loose, and retreating with Nd7 is calmer than chasing."
	if errs := planchat.VerifyPlanChatOutput(liveFEN, activePtr, chatPtr, true, ok); len(errs) > 0 {
		t.Fatalf("expected pass, got %v", errs)
	}
	bad := "Maybe try Bb4 to hit their knight."
	if errs := planchat.VerifyPlanChatOutput(liveFEN, activePtr, chatPtr, true, bad); len(errs) == 0 {
		t.Fatal("expected grounding failure for Bb4")
	}
}