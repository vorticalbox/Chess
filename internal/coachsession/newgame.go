package coachsession

import (
	"context"
	"fmt"
	"time"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

// NewGame starts or reuses an empty active game with the requested color and level.
func (s *ChessCoachSession) NewGame(ctx context.Context, generation int64, color, level string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if _, err := engine.PresetConfig(level); err != nil {
		return Status{}, err
	}
	prevID := ""
	prevUpdatedAt := ""
	if s.loaded != nil {
		prevID = s.loaded.Game.ID
		prevUpdatedAt = s.loaded.Game.UpdatedAt
	}
	if s.loaded != nil && s.isActive() && len(s.history) == 0 {
		hasCoach, err := s.store.GameHasPersistedCoachContent(ctx, s.loaded.Game.ID)
		if err != nil {
			return Status{}, err
		}
		if hasCoach {
			if err := s.insertNewGame(ctx, color, level); err != nil {
				return Status{}, err
			}
		} else if err := s.resetEmptyGame(ctx, color, level); err != nil {
			return Status{}, err
		}
	} else {
		if err := s.insertNewGame(ctx, color, level); err != nil {
			return Status{}, err
		}
	}
	s.level = level
	s.humanColor = parseHumanColor(color)
	s.history = nil
	s.humanMoveCount = 0
	s.metrics = nil
	s.loaded.Chat = nil
	s.loaded.Plans = nil
	s.planCache = nil
	s.planCacheOrder = nil

	startFEN := coachstore.StandardStartFEN
	s.chessGame, _ = buildChessGame(startFEN, nil)

	if err := s.configureOpponent(ctx); err != nil {
		return Status{}, err
	}
	if s.humanColor == chess.Black && s.isActive() {
		if err := s.maybePlayOpponent(ctx); err != nil {
			return Status{}, err
		}
		s.applyAutomaticDrawClaims()
		s.syncCompletionFromChess(ctx)
	}
	if err := s.persistBranchAndGame(ctx); err != nil {
		return Status{}, err
	}
	if prevID != "" && s.loaded != nil && s.loaded.Game.ID != prevID {
		if err := s.ensureUpdatedAfter(ctx, prevUpdatedAt); err != nil {
			return Status{}, err
		}
	}
	s.bumpGeneration()
	s.clearChatContext()
	return s.statusSnapshot(ctx)
}

// ensureUpdatedAfter keeps LatestActiveGame on the newly inserted game when
// RFC3339 timestamps share the same second as the previous unfinished game.
func (s *ChessCoachSession) ensureUpdatedAfter(ctx context.Context, prevUpdatedAt string) error {
	if s.loaded == nil || prevUpdatedAt == "" {
		return nil
	}
	if s.loaded.Game.UpdatedAt > prevUpdatedAt {
		return nil
	}
	prev, err := time.Parse(time.RFC3339, prevUpdatedAt)
	if err != nil {
		return nil
	}
	s.loaded.Game.UpdatedAt = coachstore.FormatTimestamp(prev.Add(time.Second))
	return s.store.SaveGame(ctx, &s.loaded.Game)
}

func (s *ChessCoachSession) resetEmptyGame(ctx context.Context, color, level string) error {
	g := &s.loaded.Game
	g.HumanColor = color
	g.LevelKey = level
	if elo, ok := engine.TargetElo(level); ok {
		v := int64(elo)
		g.TargetElo = &v
	}
	g.ActiveBranchID = coachstore.MainBranchID
	for i := range s.loaded.Branches {
		if s.loaded.Branches[i].ID == coachstore.MainBranchID {
			s.loaded.Branches[i].HistoryJSON = "[]"
			s.loaded.Branches[i].StartFEN = coachstore.StandardStartFEN
			if err := s.store.UpsertGameBranch(ctx, &s.loaded.Branches[i]); err != nil {
				return err
			}
			break
		}
	}
	return s.store.SaveGame(ctx, g)
}

func (s *ChessCoachSession) insertNewGame(ctx context.Context, color, level string) error {
	id, err := newGameID()
	if err != nil {
		return err
	}
	now := coachstore.NowTimestamp()
	game := &coachstore.Game{
		ID:             id,
		CreatedAt:      now,
		UpdatedAt:      now,
		HumanColor:     color,
		LevelKey:       level,
		Status:         coachstore.GameStatusActive,
		ActiveBranchID: coachstore.MainBranchID,
	}
	if elo, ok := engine.TargetElo(level); ok {
		v := int64(elo)
		game.TargetElo = &v
	}
	if err := s.store.CreateGame(ctx, game, ""); err != nil {
		return err
	}
	loaded, err := s.store.LoadGame(ctx, id)
	if err != nil {
		return err
	}
	return s.hydrate(ctx, loaded)
}

// LoadGame switches the active session to a saved game aggregate.
func (s *ChessCoachSession) LoadGame(ctx context.Context, generation int64, gameID string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	loaded, err := s.store.LoadGame(ctx, gameID)
	if err != nil {
		return Status{}, err
	}
	if err := s.hydrate(ctx, loaded); err != nil {
		return Status{}, err
	}
	if err := s.configureOpponent(ctx); err != nil {
		return Status{}, err
	}
	s.bumpGeneration()
	s.seedChatContextFromLoaded()
	return s.statusSnapshot(ctx)
}

// SetLevel updates the active game's level and reconfigures the opponent.
func (s *ChessCoachSession) SetLevel(ctx context.Context, generation int64, level string) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if _, err := engine.PresetConfig(level); err != nil {
		return Status{}, fmt.Errorf("unknown level: %w", err)
	}
	s.level = level
	s.loaded.Game.LevelKey = level
	if elo, ok := engine.TargetElo(level); ok {
		v := int64(elo)
		s.loaded.Game.TargetElo = &v
	}
	if err := s.configureOpponent(ctx); err != nil {
		return Status{}, err
	}
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return Status{}, err
	}
	s.bumpGeneration()
	s.clearChatContext()
	return s.statusSnapshot(ctx)
}
