package planchat

import (
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/plancoach"
)

const planChatSystem = "You are a warm, direct chess coach in a side chat beside the board. Use only verified facts provided. Write 1–3 short plain-English sentences. Refer to pieces with their squares (for example, their pawn on h3). Do not suggest moves unless the facts explicitly include an answer move."

// BuildPlanChatPrompt builds the user prompt for plan chat at the current position.
// When allowAnswer is false, best-move fields are omitted from every fact block (mirror nudge/pointer).
func BuildPlanChatPrompt(input ChatInput, allowAnswer bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Live position (FEN): %s\n", strings.TrimSpace(input.FEN))
	if input.HumanColor != "" {
		fmt.Fprintf(&b, "You are coaching the player (%s to move in the live position).\n", input.HumanColor)
	}
	if input.ActivePlanFacts != nil {
		b.WriteString("\nActive checked plan facts:\n")
		appendPlanFacts(&b, *input.ActivePlanFacts, allowAnswer)
	}
	if input.ChatLineFacts != nil {
		b.WriteString("\nUser-suggested line (engine-checked on a board copy):\n")
		appendPlanFacts(&b, *input.ChatLineFacts, allowAnswer)
	}
	if len(input.ChatTurns) > 0 {
		b.WriteString("\nRecent chat at this position:\n")
		for _, t := range input.ChatTurns {
			role := strings.TrimSpace(t.Role)
			if role == "" {
				continue
			}
			fmt.Fprintf(&b, "%s: %s\n", role, strings.TrimSpace(t.Content))
		}
	}
	b.WriteString("\nReply to the latest user message using only the facts above.")
	if !allowAnswer {
		b.WriteString(" Do NOT name or describe the engine best move or its destination square.")
	}
	return b.String()
}

func appendPlanFacts(b *strings.Builder, facts plancoach.PlanCoachFacts, allowAnswer bool) {
	if facts.Holds {
		b.WriteString("Outcome: the submitted plan holds under engine analysis.\n")
	} else {
		fmt.Fprintf(b, "Outcome: the plan breaks (%s).\n", facts.BreakKind)
		if facts.BreakPlayerSAN != "" {
			fmt.Fprintf(b, "Trouble move: %s (%s)\n", facts.BreakPlayerSAN, facts.BreakPlayerUCI)
		}
		if facts.TroublePiece != "" && facts.TroubleTo != "" {
			fmt.Fprintf(b, "Player %s on %s is involved.\n", facts.TroublePiece, facts.TroubleTo)
		}
	}
	fmt.Fprintf(b, "Consequence class: %s\n", facts.ConsequenceClass)
	if facts.Punishing != nil {
		pf := facts.Punishing
		fmt.Fprintf(b, "Punishing piece: %s on %s (from %s)\n", pieceLabel(pf.Piece), pf.ToSquare, pf.FromSquare)
		if pf.IsCapture && pf.CapturedPiece != "" {
			fmt.Fprintf(b, "Capture target: %s on %s\n", pieceLabel(pf.CapturedPiece), pf.ToSquare)
		}
	}
	if facts.MissedOpponentReply != "" {
		fmt.Fprintf(b, "Opponent reply to respect: %s\n", facts.MissedOpponentReply)
	}
	if len(facts.CreditPlies) > 0 {
		b.WriteString("Sound player plies before trouble:\n")
		for _, c := range facts.CreditPlies {
			fmt.Fprintf(b, "- %s (%s)\n", c.SAN, c.GradeCode)
		}
	}
	if strings.TrimSpace(facts.Note) != "" {
		fmt.Fprintf(b, "Player note: %s\n", facts.Note)
	}
	if allowAnswer {
		if facts.BestSAN != "" {
			line := facts.BestSAN
			if len(facts.BestPV) > 0 {
				line = strings.Join(facts.BestPV, " ")
			}
			fmt.Fprintf(b, "Better move: %s (%s) — %s from %s to %s",
				facts.BestSAN, facts.BestUCI, facts.BestPiece, facts.BestOrigin, facts.BestDest)
			if facts.BestIsCapture && facts.BestCapturedPiece != "" {
				fmt.Fprintf(b, ", capturing %s", facts.BestCapturedPiece)
			}
			fmt.Fprintf(b, ". Short line: %s\n", line)
		}
	}
}

func pieceLabel(symbol string) string {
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