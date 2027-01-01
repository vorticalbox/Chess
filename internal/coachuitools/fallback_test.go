package coachuitools_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
	"github.com/vorticalbox/chess/internal/socratichint"
)

func TestNg4FallbackBuilder(t *testing.T) {
	t.Parallel()
	wasLast := true
	fen := "r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19"
	facts := plancoach.PlanCoachFacts{
		BreakPly: 2,
		Punishing: &plancheck.PunishingFacts{
			FromSquare: "h3",
			ToSquare:   "g4",
		},
		Result: plancheck.Result{
			StartFEN: fen,
			Plies: []plancheck.PlyResult{{
				PlyIndex: 2,
				PunishingFacts: &plancheck.PunishingFacts{
					FromSquare:    "h3",
					ToSquare:      "g4",
					WasLastToMove: &wasLast,
				},
				RefutationFrames: []plancheck.ReplayFrameJSON{{
					UCI:  "h3g4",
					SAN:  "hxg4",
					From: "h3",
					To:   "g4",
					FEN:  fen,
				}},
			}},
		},
	}
	actions := coachuitools.FallbackFromPlanCheck(facts)
	if len(actions) < 3 {
		t.Fatalf("want highlight+arrow+show_line, got %d", len(actions))
	}
	var haveHL, haveArrow, haveLine bool
	for _, a := range actions {
		switch v := a.(type) {
		case coachuitools.HighlightSquaresAction:
			if len(v.Squares) == 2 && v.Squares[0] == "h3" && v.Squares[1] == "g4" {
				haveHL = true
			}
		case coachuitools.DrawArrowsAction:
			if len(v.Arrows) == 1 && v.Arrows[0].From == "h3" && v.Arrows[0].To == "g4" {
				haveArrow = true
			}
		case coachuitools.ShowLineAction:
			if len(v.Frames) == 1 && v.Frames[0].SAN == "hxg4" {
				haveLine = true
			}
		}
	}
	if !haveHL || !haveArrow || !haveLine {
		t.Fatalf("missing fallback parts: hl=%v arrow=%v line=%v actions=%+v", haveHL, haveArrow, haveLine, actions)
	}
}

func TestHintFallbackSurvivesHintDataBans(t *testing.T) {
	t.Parallel()
	facts := plancoach.PlanCoachFacts{
		BreakPly: 0,
		Punishing: &plancheck.PunishingFacts{
			FromSquare: "h3",
			ToSquare:   "g4",
		},
	}
	// Bans top moves on e5/e7 but not punishing h3/g4 threat marks.
	data := socratichint.HintData{
		DestSquares: map[string]struct{}{"e5": {}},
		Candidates: []socratichint.HintCandidate{{
			Origin:     "e7",
			DestSquare: "e5",
		}},
	}
	actions := coachuitools.FallbackFromPlanCheckForHint(facts, data)
	if len(actions) < 2 {
		t.Fatalf("threat marks should survive hint bans, got %+v", actions)
	}
}

func TestHintFallbackDropsWhenPunishingSquaresBanned(t *testing.T) {
	t.Parallel()
	facts := plancoach.PlanCoachFacts{
		Punishing: &plancheck.PunishingFacts{FromSquare: "g4", ToSquare: "h3"},
	}
	data := socratichint.HintData{
		DestSquares: map[string]struct{}{"g4": {}},
	}
	if actions := coachuitools.FallbackFromPlanCheckForHint(facts, data); len(actions) != 0 {
		t.Fatalf("expected drop when punishing square banned, got %+v", actions)
	}
}