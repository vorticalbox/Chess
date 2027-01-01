package plancoach

import (
	"fmt"
	"strings"
)

// RenderPlanStepTemplate returns a deterministic per-level coaching line from
// Phase 5 plan facts. It does not reuse plancheck summary templates.
func RenderPlanStepTemplate(facts PlanCoachFacts, level Level) string {
	switch level {
	case LevelNudge:
		return renderNudgeTemplate(facts)
	case LevelPointer:
		return renderPointerTemplate(facts)
	case LevelAnswer:
		return renderAnswerTemplate(facts)
	default:
		return renderNudgeTemplate(facts)
	}
}

func renderNudgeTemplate(facts PlanCoachFacts) string {
	if facts.Holds {
		return "Your plan survives the lines we checked — keep scanning for how their pieces can still crowd your king or loose material."
	}
	switch facts.ConsequenceClass {
	case ConsequenceCapture:
		if facts.TroublePiece != "" && facts.TroubleTo != "" {
			return fmt.Sprintf("Your %s on %s runs into a capture — the planned line gives them a free shot.", facts.TroublePiece, facts.TroubleTo)
		}
		return "Your planned move walks into a capture before your idea pays off."
	case ConsequenceCheck:
		if facts.TroublePiece != "" && facts.TroubleTo != "" {
			return fmt.Sprintf("The follow-up lets them land a check while your %s on %s is still loose.", facts.TroublePiece, facts.TroubleTo)
		}
		return "The plan opens a check you cannot ignore."
	default:
		if facts.TroublePiece != "" && facts.TroubleTo != "" {
			return fmt.Sprintf("Your %s on %s is the sore spot — they have a stronger reply than you counted on.", facts.TroublePiece, facts.TroubleTo)
		}
		if facts.BreakPlayerSAN != "" {
			return fmt.Sprintf("%s runs into a stronger reply than you counted on.", facts.BreakPlayerSAN)
		}
		return "Something in this plan runs into a stronger reply than you counted on."
	}
}

func renderPointerTemplate(facts PlanCoachFacts) string {
	if facts.Holds {
		return "Look closely at how their pieces still aim at your king-side pawns — that is the hidden pressure if they improve a piece."
	}
	if facts.Punishing != nil {
		pf := facts.Punishing
		piece := pieceLabelFromSymbol(pf.Piece)
		if pf.IsCapture && pf.CapturedPiece != "" {
			return fmt.Sprintf("You missed that their %s on %s can take your %s.", piece, pf.FromSquare, pieceLabelFromSymbol(pf.CapturedPiece))
		}
		if pf.GivesCheck {
			return fmt.Sprintf("Their %s on %s is the problem — it lands a check you did not budget for.", piece, pf.FromSquare)
		}
		if pf.WasLastToMove != nil && *pf.WasLastToMove {
			return fmt.Sprintf("Watch the %s that just hopped to %s — that is the piece refuting your idea.", piece, pf.ToSquare)
		}
		return fmt.Sprintf("Their %s on %s is the feature you overlooked.", piece, pf.ToSquare)
	}
	if facts.MissedOpponentReply != "" {
		return fmt.Sprintf("They are not obliged to cooperate — a move like %s is the reply you need to respect.", facts.MissedOpponentReply)
	}
	if facts.TroublePiece != "" && facts.TroubleTo != "" {
		return fmt.Sprintf("Revisit the %s on %s before you push the rest of the line.", facts.TroublePiece, facts.TroubleTo)
	}
	return "There is a piece or square in this line that you are not respecting yet."
}

func renderAnswerTemplate(facts PlanCoachFacts) string {
	var b strings.Builder
	if facts.Holds {
		b.WriteString("Your plan holds against the checks we ran. ")
		if len(facts.CreditPlies) > 0 {
			b.WriteString(creditSentence(facts.CreditPlies))
			b.WriteString(" ")
		}
		b.WriteString("Stay alert for stronger tries from your opponent on the next plies.")
		return strings.TrimSpace(b.String())
	}

	if strings.TrimSpace(facts.Note) != "" {
		fmt.Fprintf(&b, "You wrote that you wanted %q. ", facts.Note)
	} else {
		b.WriteString("You did not leave a stated goal for this plan. ")
	}

	if facts.Punishing != nil {
		pf := facts.Punishing
		fmt.Fprintf(&b, "%s backfires because their %s on %s punishes it. ",
			facts.BreakPlayerSAN, pieceLabelFromSymbol(pf.Piece), pf.ToSquare)
	} else if facts.MissedOpponentReply != "" {
		fmt.Fprintf(&b, "%s fails once they answer with %s. ", facts.BreakPlayerSAN, facts.MissedOpponentReply)
	} else if facts.BreakPlayerSAN != "" {
		fmt.Fprintf(&b, "%s is the move that cracks the line. ", facts.BreakPlayerSAN)
	}

	if facts.BestSAN != "" {
		fmt.Fprintf(&b, "Instead, %s is the move to favor", facts.BestSAN)
		if facts.BestIsCapture && facts.BestCapturedPiece != "" {
			fmt.Fprintf(&b, ", capturing their %s on %s", facts.BestCapturedPiece, facts.BestDest)
		} else if facts.BestDest != "" {
			fmt.Fprintf(&b, ", heading to %s", facts.BestDest)
		}
		b.WriteString(". ")
	}

	if len(facts.CreditPlies) > 0 {
		b.WriteString(creditSentence(facts.CreditPlies))
		b.WriteString(" ")
	}
	b.WriteString("Habit: before committing, name the square your opponent's last move just attacked.")
	return strings.TrimSpace(b.String())
}

func creditSentence(credits []CreditPly) string {
	if len(credits) == 0 {
		return ""
	}
	sans := make([]string, 0, len(credits))
	for _, c := range credits {
		if c.SAN != "" {
			sans = append(sans, c.SAN)
		}
	}
	if len(sans) == 0 {
		return "You had sound intentions earlier in the line."
	}
	return fmt.Sprintf("Credit where it is due: %s was on the right track before things slipped.", strings.Join(sans, ", "))
}