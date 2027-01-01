package planchat

import (
	"context"
	"strings"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
)

// VerifierFactsForVisuals returns facts for Socratic UI stripping at the live FEN.
// LLM prompts use separate fact sets; best-move fields here never go to the model.
func VerifierFactsForVisuals(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	input ChatInput,
	allowAnswer bool,
) (*plancoach.PlanCoachFacts, error) {
	return plancoach.PlanFactsForVisualFilter(ctx, analysis, strings.TrimSpace(input.FEN), allowAnswer, PlanFactsForVisuals(input))
}
