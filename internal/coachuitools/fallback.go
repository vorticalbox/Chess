package coachuitools

import (
	"strings"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
	"github.com/vorticalbox/chess/internal/socratichint"
)

// FallbackFromPlanCheck builds deterministic threat visuals after a punished plan break.
func FallbackFromPlanCheck(facts plancoach.PlanCoachFacts) []UIAction {
	return fallbackPunishingVisuals(facts, nil)
}

// FallbackFromPlanCheckForHint returns punishing/threat marks that survive HintData bans.
func FallbackFromPlanCheckForHint(facts plancoach.PlanCoachFacts, data socratichint.HintData) []UIAction {
	return fallbackPunishingVisuals(facts, &data)
}

func fallbackPunishingVisuals(facts plancoach.PlanCoachFacts, hint *socratichint.HintData) []UIAction {
	pf := facts.Punishing
	if pf == nil && facts.BreakPly >= 0 {
		for _, ply := range facts.Result.Plies {
			if ply.PlyIndex == facts.BreakPly {
				pf = ply.PunishingFacts
				break
			}
		}
	}
	if pf == nil {
		return nil
	}
	from := strings.ToLower(strings.TrimSpace(pf.FromSquare))
	to := strings.ToLower(strings.TrimSpace(pf.ToSquare))
	if from == "" || to == "" {
		return nil
	}
	if hint != nil {
		banned := hintBannedSquares(*hint)
		if banned[from] || banned[to] {
			return nil
		}
	}

	var actions []UIAction
	actions = append(actions, HighlightSquaresAction{
		Type:    TypeHighlightSquares,
		Squares: []string{from, to},
		Role:    "threat",
	})
	actions = append(actions, DrawArrowsAction{
		Type: TypeDrawArrows,
		Arrows: []Arrow{{
			From: from,
			To:   to,
			Role: "threat",
		}},
	})

	frames := refutationFrames(facts)
	if len(frames) > 0 {
		moves := make([]string, 0, len(frames))
		for _, f := range frames {
			moves = append(moves, f.SAN)
		}
		actions = append(actions, ShowLineAction{
			Type:   TypeShowLine,
			Moves:  moves,
			Label:  "Refutation",
			Frames: frames,
		})
	}
	return actions
}

func refutationFrames(facts plancoach.PlanCoachFacts) []engine.ReplayFrame {
	if facts.BreakPly < 0 {
		return nil
	}
	for _, ply := range facts.Result.Plies {
		if ply.PlyIndex != facts.BreakPly {
			continue
		}
		if len(ply.RefutationFrames) > 0 {
			return replayJSONToEngine(ply.RefutationFrames)
		}
		if len(ply.RefutationLineSAN) > 0 {
			break
		}
	}
	return nil
}

func replayJSONToEngine(in []plancheck.ReplayFrameJSON) []engine.ReplayFrame {
	if len(in) == 0 {
		return nil
	}
	out := make([]engine.ReplayFrame, len(in))
	for i, f := range in {
		out[i] = engine.ReplayFrame{
			UCI:         f.UCI,
			SAN:         f.SAN,
			From:        f.From,
			To:          f.To,
			FEN:         f.FEN,
			CheckSquare: f.CheckSquare,
		}
	}
	return out
}