package coachsession

import (
	"context"
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

// PlayMove validates and plays a human UCI move, grades it, persists state,
// and plays an opponent reply when the game remains active.
func (s *ChessCoachSession) PlayMove(ctx context.Context, generation int64, uci string) (MoveResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return MoveResult{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return MoveResult{}, ErrNoActiveGame
	}
	if !s.isActive() {
		return MoveResult{}, ErrGameCompleted
	}
	pos := s.currentPosition()
	if pos == nil {
		return MoveResult{}, fmt.Errorf("coachsession: no position")
	}
	if !isHumanTurn(pos, s.humanColor) {
		return MoveResult{}, fmt.Errorf("coachsession: not human turn")
	}
	if err := s.configureOpponent(ctx); err != nil {
		return MoveResult{}, err
	}

	move, err := chess.UCI().Decode(pos, uci)
	if err != nil || !pos.IsLegal(move) {
		return MoveResult{}, ErrIllegalMove
	}
	grade, detail, err := s.gradeHumanMove(ctx, pos, &move, uci)
	if err != nil {
		return MoveResult{}, err
	}

	if _, err := s.chessGame.Move(move, nil); err != nil {
		return MoveResult{}, fmt.Errorf("apply human move: %w", err)
	}
	s.history = append(s.history, uci)
	s.humanMoveCount++
	ply := int64(len(s.history))

	if err := s.persistGradeMetric(ctx, ply, grade, detail); err != nil {
		return MoveResult{}, err
	}

	s.applyAutomaticDrawClaims()
	s.syncCompletionFromChess()
	if s.isActive() {
		if err := s.maybePlayOpponent(ctx); err != nil {
			return MoveResult{}, err
		}
		s.applyAutomaticDrawClaims()
		s.syncCompletionFromChess()
	}

	if err := s.persistBranchAndGame(ctx); err != nil {
		return MoveResult{}, err
	}
	s.bumpGeneration()
	if err := s.persistPositionDivider(ctx); err != nil {
		return MoveResult{}, err
	}
	status, err := s.statusSnapshot(ctx)
	if err != nil {
		return MoveResult{}, err
	}
	return MoveResult{
		Grade: MoveGradeResult{
			Code:   grade.Code,
			Label:  grade.Label,
			LossCP: grade.LossCP,
			Ply:    ply,
		},
		Status: status,
	}, nil
}

func (s *ChessCoachSession) maybePlayOpponent(ctx context.Context) error {
	pos := s.currentPosition()
	if pos == nil || !s.isActive() {
		return nil
	}
	if !isEngineTurn(pos, s.humanColor) {
		return nil
	}
	if err := s.configureOpponent(ctx); err != nil {
		return err
	}
	cfg, err := engine.PresetConfig(s.level)
	if err != nil {
		return err
	}
	result, err := s.opponent.PlayMove(ctx, pos, &cfg)
	if err != nil {
		return err
	}
	if result.Move == nil {
		return fmt.Errorf("opponent returned nil move")
	}
	uci, err := chess.UCI().Encode(pos, *result.Move)
	if err != nil {
		uci = result.Move.From().String() + result.Move.To().String()
	}
	if _, err := s.chessGame.Move(*result.Move, nil); err != nil {
		return fmt.Errorf("apply opponent move: %w", err)
	}
	s.history = append(s.history, uci)
	return nil
}

func (s *ChessCoachSession) persistBranchAndGame(ctx context.Context) error {
	branch := activeBranch(s.loaded)
	for i := range s.loaded.Branches {
		if s.loaded.Branches[i].ID == branch.ID {
			s.loaded.Branches[i].HistoryJSON = encodeHistoryJSON(s.history)
			branch = s.loaded.Branches[i]
			break
		}
	}
	if err := s.store.UpsertGameBranch(ctx, &branch); err != nil {
		return err
	}
	s.loaded.Game.PGNSnapshot = s.exportPGNUnlocked()
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	return s.store.SaveGame(ctx, &s.loaded.Game)
}