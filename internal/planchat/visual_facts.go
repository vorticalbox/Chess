package planchat

import (
	"context"
	"strings"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
)

// VerifierFactsForVisuals returns facts for Socratic UI stripping. Checked plan
// facts take precedence; when allowAnswer is false and none exist, best-move
// fields are filled from analysis only (never added to the LLM prompt).
func VerifierFactsForVisuals(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	input ChatInput,
	allowAnswer bool,
) (*plancoach.PlanCoachFacts, error) {
	if plan := PlanFactsForVisuals(input); plan != nil {
		return plan, nil
	}
	if allowAnswer {
		return nil, nil
	}
	fen := strings.TrimSpace(input.FEN)
	if analysis == nil || fen == "" {
		return nil, nil
	}
	facts, err := plancoach.BuildLiveBestMoveFacts(ctx, analysis, fen)
	if err != nil {
		return nil, err
	}
	if facts.BestSAN == "" && facts.BestUCI == "" {
		return nil, nil
	}
	return &facts, nil
}
