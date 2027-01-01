package planchat

import (
	"strings"

	"github.com/vorticalbox/chess/internal/plancoach"
)

const (
	templateAmbiguous = "I'm not sure which exact move you mean — play that idea on the board in Plan mode so we can check a precise line together."
	templateIllegal   = "That move is not legal in the current position on the board."
)

// RenderAmbiguousTemplate returns the deterministic ambiguity response (no LLM).
func RenderAmbiguousTemplate() string {
	return templateAmbiguous
}

// RenderIllegalTemplate returns the deterministic illegal-move response (no LLM).
func RenderIllegalTemplate(token string) string {
	if strings.TrimSpace(token) != "" {
		return "The move " + strings.TrimSpace(token) + " is not legal in the current position on the board."
	}
	return templateIllegal
}

// RenderChatFallbackTemplate returns non-spoiling prose when the LLM path fails verification or is offline.
func RenderChatFallbackTemplate(active *plancoach.PlanCoachFacts) string {
	if active != nil {
		return plancoach.RenderPlanStepTemplate(*active, plancoach.LevelNudge)
	}
	return "Look over the live position again — name which of your pieces is undefended or which square your opponent just pressured before you commit."
}