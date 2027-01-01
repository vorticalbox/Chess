package coachsession

import (
	"context"
	"fmt"
	"strings"
)

// SetModel updates the active LLM model for coaching requests.
func (s *ChessCoachSession) SetModel(ctx context.Context, generation int64, model string) (Status, error) {
	s.mu.Lock()
	if generation != s.generation {
		s.mu.Unlock()
		return Status{}, ErrStaleGeneration
	}
	model = strings.TrimSpace(model)
	if model == "" {
		s.mu.Unlock()
		return Status{}, fmt.Errorf("coachsession: model is required")
	}
	s.ensureModelNamesUnlocked(ctx)
	allowed := model == s.llm.DefaultModel()
	for _, name := range s.modelNames {
		if name == model {
			allowed = true
			break
		}
	}
	if !allowed {
		s.mu.Unlock()
		return Status{}, fmt.Errorf("coachsession: unknown model %q", model)
	}
	s.model = model
	s.bumpGeneration()
	s.clearChatContext()
	s.mu.Unlock()

	s.refreshModelNames(ctx)

	s.mu.Lock()
	defer s.mu.Unlock()
	return s.statusSnapshot(ctx)
}