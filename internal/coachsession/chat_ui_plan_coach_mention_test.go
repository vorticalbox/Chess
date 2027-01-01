package coachsession

import (
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestPlanCoachPlayerMentionTextIncludesSavedPlanMoves(t *testing.T) {
	t.Parallel()
	result := plancheck.Result{
		Plies: []plancheck.PlyResult{{
			UCI: "e2e4",
			SAN: "e4",
		}},
	}
	got := planCoachPlayerMentionText("", result)
	if got != "e4 e2e4" {
		t.Fatalf("mention text = %q, want saved plan SAN/UCI", got)
	}
	withChat := planCoachPlayerMentionText("What about d4?", result)
	if withChat != "e4 e2e4 What about d4?" {
		t.Fatalf("mention text with chat = %q", withChat)
	}
}

func TestPlanCoachSavedPlanMentionAllowsOpenForkSeedWithoutChat(t *testing.T) {
	t.Parallel()
	pos, err := chess.ParseFEN(chess.StartingPosition().FEN())
	if err != nil {
		t.Fatal(err)
	}
	result := plancheck.Result{
		Plies: []plancheck.PlyResult{{
			UCI: "e2e4",
			SAN: "e4",
		}},
	}
	playerText := planCoachPlayerMentionText("", result)
	action := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Try e4",
		SeedMoves: []string{"e4"},
	}
	facts := plancoach.PlanCoachFacts{Result: result, Holds: true}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanNudge,
		AllowAnswer: false,
		PlanFacts:   &facts,
		PlayerText:  playerText,
	})
	if len(out) != 1 {
		t.Fatalf("want open_fork kept for saved-plan seed, got %+v (playerText=%q)", out, playerText)
	}
}

func TestPlanCoachSavedPlanMentionStillDropsUnlistedSeed(t *testing.T) {
	t.Parallel()
	pos, err := chess.ParseFEN(chess.StartingPosition().FEN())
	if err != nil {
		t.Fatal(err)
	}
	result := plancheck.Result{
		Plies: []plancheck.PlyResult{{
			UCI: "e2e4",
			SAN: "e4",
		}},
	}
	playerText := planCoachPlayerMentionText("", result)
	action := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Try Na5",
		SeedMoves: []string{"Na5"},
	}
	facts := plancoach.PlanCoachFacts{Result: result, Holds: true}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanNudge,
		AllowAnswer: false,
		PlanFacts:   &facts,
		PlayerText:  playerText,
	})
	if len(out) != 0 {
		t.Fatalf("want unmentioned non-plan seed dropped, got %+v", out)
	}
}