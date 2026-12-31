package coachsession

import (
	"context"
	"fmt"
	"strings"
)

// SetModel updates the active LLM model for coaching requests.
func (s *ChessCoachSession) SetModel(ctx context.Context, generation int64, model string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	model = strings.TrimSpace(model)
	if model == "" {
		return Status{}, fmt.Errorf("coachsession: model is required")
	}
	allowed := false
	models, _ := s.llm.ListModels(ctx)
	for _, m := range models {
		if m.Name == model || m.ID == model {
			allowed = true
			break
		}
	}
	if !allowed && model != s.llm.DefaultModel() {
		return Status{}, fmt.Errorf("coachsession: unknown model %q", model)
	}
	s.model = model
	s.bumpGeneration()
	return s.statusSnapshot(ctx)
}