package plancoach

import (
	"fmt"
	"strings"
)

const planCoachSystem = "You are a warm, direct chess coach. Use only the verified facts provided. Write 1–3 short plain-English sentences. Refer to pieces with their squares (for example, their pawn on h3)."

// BuildPlanCoachPrompt builds the user prompt for the given disclosure level.
// Nudge and pointer omit the better move (SAN, UCI, and continuation).
func BuildPlanCoachPrompt(facts PlanCoachFacts, level Level) string {
	var b strings.Builder
	b.WriteString("Verified plan facts:\n")

	if facts.Holds {
		b.WriteString("Outcome: the submitted plan holds under engine analysis.\n")
	} else {
		fmt.Fprintf(&b, "Outcome: the plan breaks (%s).\n", facts.BreakKind)
		if facts.BreakPlayerSAN != "" {
			fmt.Fprintf(&b, "Trouble move: %s (%s)\n", facts.BreakPlayerSAN, facts.BreakPlayerUCI)
		}
		if facts.TroublePiece != "" && facts.TroubleTo != "" {
			fmt.Fprintf(&b, "Your %s on %s is involved.\n", facts.TroublePiece, facts.TroubleTo)
		}
	}

	switch level {
	case LevelNudge:
		fmt.Fprintf(&b, "Consequence class: %s\n", facts.ConsequenceClass)
		b.WriteString("Task: Write one short nudge about what is vulnerable or what goes wrong.\n")
		b.WriteString("Do NOT mention the better move, engine best line, or punishing capture square details.\n")
	case LevelPointer:
		fmt.Fprintf(&b, "Consequence class: %s\n", facts.ConsequenceClass)
		appendPunishingFacts(&b, facts)
		if facts.MissedOpponentReply != "" {
			fmt.Fprintf(&b, "Opponent had a stronger reply such as %s.\n", facts.MissedOpponentReply)
		}
		b.WriteString("Task: Point to the piece or feature the player missed in one or two sentences.\n")
		b.WriteString("Do NOT mention the better move or engine best line.\n")
	case LevelAnswer:
		appendFullAnswerFacts(&b, facts)
	default:
		b.WriteString("Task: Explain the plan using only these facts.\n")
	}

	if len(facts.CreditPlies) > 0 {
		b.WriteString("Sound player moves before the trouble:\n")
		for _, c := range facts.CreditPlies {
			fmt.Fprintf(&b, "- %s (%s)\n", c.SAN, c.GradeCode)
		}
	}

	b.WriteString("Do not invent moves, squares, or captures not listed above.")
	return b.String()
}

func appendPunishingFacts(b *strings.Builder, facts PlanCoachFacts) {
	if facts.Punishing == nil {
		return
	}
	pf := facts.Punishing
	piece := pieceLabelFromSymbol(pf.Piece)
	fmt.Fprintf(b, "Punishing piece: %s on %s (from %s)\n", piece, pf.ToSquare, pf.FromSquare)
	if pf.IsCapture && pf.CapturedPiece != "" {
		fmt.Fprintf(b, "Capture target: %s on %s\n", pieceLabelFromSymbol(pf.CapturedPiece), pf.ToSquare)
	}
	if pf.GivesCheck {
		b.WriteString("The refutation gives check.\n")
	}
	if pf.WasLastToMove != nil && *pf.WasLastToMove {
		b.WriteString("That piece just moved.\n")
	}
}

func appendFullAnswerFacts(b *strings.Builder, facts PlanCoachFacts) {
	if strings.TrimSpace(facts.Note) == "" {
		b.WriteString("Note: The user did not leave a note; do NOT invent or guess their motive.\n")
	} else {
		fmt.Fprintf(b, "Player note (use verbatim if referencing their goal): %s\n", facts.Note)
	}
	appendPunishingFacts(b, facts)
	if facts.MissedOpponentReply != "" {
		fmt.Fprintf(b, "Missed opponent reply: %s\n", facts.MissedOpponentReply)
	}
	if facts.BestSAN != "" {
		line := facts.BestSAN
		if len(facts.BestPV) > 0 {
			line = strings.Join(facts.BestPV, " ")
		}
		fmt.Fprintf(b, "Better move: %s (%s) — your %s from %s to %s",
			facts.BestSAN, facts.BestUCI, facts.BestPiece, facts.BestOrigin, facts.BestDest)
		if facts.BestIsCapture && facts.BestCapturedPiece != "" {
			fmt.Fprintf(b, ", capturing their %s", facts.BestCapturedPiece)
		}
		fmt.Fprintf(b, ". Short line: %s\n", line)
	}
	b.WriteString("Task: Cover (1) what they were going for (only from the note if any), (2) what goes wrong, (3) what they missed, and (4) one concrete habit. Include the better move.\n")
}

func pieceLabelFromSymbol(symbol string) string {
	if symbol == "" {
		return "piece"
	}
	c := symbol[0]
	if c >= 'a' && c <= 'z' {
		c -= 32
	}
	switch c {
	case 'Q':
		return "queen"
	case 'R':
		return "rook"
	case 'B':
		return "bishop"
	case 'N':
		return "knight"
	case 'P':
		return "pawn"
	case 'K':
		return "king"
	default:
		return "piece"
	}
}