package coachsession

import (
	"context"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// ListGames returns saved games from the store.
func (s *ChessCoachSession) ListGames(ctx context.Context) ([]coachstore.Game, error) {
	return s.store.ListGames(ctx)
}