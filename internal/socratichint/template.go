package socratichint

// RenderHintTemplate returns deterministic level text guaranteed for VerifySocraticHint.
func RenderHintTemplate(data HintData, level Level) string {
	squareOK := func(sq string) bool {
		if sq == "" {
			return false
		}
		_, banned := data.DestSquares[sq]
		return !banned
	}

	switch level {
	case Level1:
		if data.InRealDanger {
			return "What is the most urgent threat against your position right now?"
		}
		if data.SoleGoodMove {
			return "What problem in the position needs fixing before anything else?"
		}
		return "Before you commit, what is the biggest tactical or safety issue you should account for?"
	case Level2:
		if data.InRealDanger {
			if len(data.Threats.LastMoveTargets) > 0 {
				// square-less if needed
				if squareOK(data.Threats.LastMoveTargets[0]) {
					return "Is anything of yours left vulnerable along the line their last move opened?"
				}
			}
			if len(data.Threats.Hanging) > 0 {
				if squareOK(data.Threats.Hanging[0].Square) {
					return "Do you have a piece that is attacked and not adequately protected?"
				}
			}
			return "Are all of your pieces still safe from the threat you face?"
		}
		switch data.SharedIdea {
		case "tactics":
			return "Look for forcing moves — what checks, captures, or threats are in the air?"
		case "development":
			return "Which undeveloped piece could join the fight most effectively without ignoring safety?"
		default:
			return "What do your strongest options have in common once you scan the whole board?"
		}
	case Level3:
		if data.InRealDanger {
			return "Is any of their pieces sitting undefended while they keep up the pressure?"
		}
		if data.InCheck {
			return "What are all the ways you must stop the check before doing anything else?"
		}
		return "Which part of the board needs attention first — king safety, loose pieces, or open lines?"
	default:
		return "What should you verify on the board before playing?"
	}
}
