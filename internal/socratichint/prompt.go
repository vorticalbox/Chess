package socratichint

import (
	"fmt"
	"strings"
)

const hintSystem = "You are a warm Socratic chess coach. Reply with exactly one or two short sentences, usually as a single question. Use plain language. Never guess facts beyond those supplied."

// BuildSocraticHintPrompt builds the user prompt for the given hint level.
func BuildSocraticHintPrompt(data HintData, level Level) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Position FEN (side to move: %s).\n", sideLabel(data.Turn))
	fmt.Fprintf(&b, "in_real_danger=%v in_check=%v sole_good_move=%v shared_idea=%q\n",
		data.InRealDanger, data.InCheck, data.SoleGoodMove, data.SharedIdea)

	if data.InRealDanger {
		b.WriteString("Threat context (never name squares from the candidate move list):\n")
		if data.InCheck {
			b.WriteString("- Your king is in check.\n")
		}
		if len(data.Threats.Hanging) > 0 {
			b.WriteString("- You have attacked, undefended pieces.\n")
		}
		if len(data.Threats.LastMoveTargets) > 0 {
			b.WriteString("- The opponent's last move opened new pressure.\n")
		}
		if data.Threats.NullMoveLine != nil {
			b.WriteString("- A pass would let the opponent strike hard.\n")
		}
	} else {
		b.WriteString("Top-move shape (do not name moves, destination squares, or which of your pieces to move):\n")
		fmt.Fprintf(&b, "- Engine sees %d strong options; shared theme=%q.\n", len(data.Candidates), data.SharedIdea)
	}

	switch level {
	case Level1:
		b.WriteString("Hint level 1: ask one broad thing to think about (threat first if in_real_danger).\n")
	case Level2:
		b.WriteString("Hint level 2: ask a narrower question about the threatened area or shared idea without banned squares or your piece names.\n")
	case Level3:
		b.WriteString("Hint level 3: give the narrowest remaining non-leaking cue (king safety, loose pieces, open lines, wing).\n")
	default:
		b.WriteString("Hint level: stay general.\n")
	}

	b.WriteString("Rules: NEVER mention any top-3 move in SAN or UCI. NEVER mention ANY destination square of the top three moves anywhere in the text — even if an enemy piece sits on that square. Do not name which of your pieces to move. General safety questions and their/ opponent piece mentions (without those squares) are allowed.")
	return b.String()
}