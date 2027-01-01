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
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		return MoveResult{}, err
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
	s.syncCompletionFromChess(ctx)
	if s.isActive() && !s.sandboxFinished {
		if err := s.maybePlayOpponent(ctx); err != nil {
			return MoveResult{}, err
		}
		s.applyAutomaticDrawClaims()
		s.syncCompletionFromChess(ctx)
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

// ensureOpponentRepliedAfterBranchLoad plays one engine reply when a fork or branch
// switch leaves the sandbox at the opponent's turn (no post-fork moves yet).
func (s *ChessCoachSession) ensureOpponentRepliedAfterBranchLoad(ctx context.Context) error {
	if s.sandboxFinished || !s.isActive() {
		return nil
	}
	pos := s.currentPosition()
	if pos == nil || !isEngineTurn(pos, s.humanColor) {
		return nil
	}
	if err := s.maybePlayOpponent(ctx); err != nil {
		return err
	}
	s.applyAutomaticDrawClaims()
	s.syncCompletionFromChess(ctx)
	return s.persistBranchAndGame(ctx)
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
	if err := s.syncActiveHistoryToTree(); err != nil {
		return err
	}
	branchID := s.loaded.Game.ActiveBranchID
	if branchID == "" {
		branchID = coachstore.MainBranchID
	}
	var row coachstore.GameBranch
	for i := range s.loaded.Branches {
		if s.loaded.Branches[i].ID == branchID {
			row = s.loaded.Branches[i]
			break
		}
	}
	if row.ID == "" {
		row = activeBranch(s.loaded)
	}
	if branchID == coachstore.MainBranchID {
		row.HistoryJSON = encodeHistoryJSON(s.history)
		row.RootMovesUCIJSON = "[]"
	} else {
		forkPly := int(row.ForkPly)
		if forkPly < 0 {
			forkPly = 0
		}
		if forkPly > len(s.history) {
			forkPly = len(s.history)
		}
		row.HistoryJSON = encodeHistoryJSON(s.history[forkPly:])
	}
	for i := range s.loaded.Branches {
		if s.loaded.Branches[i].ID == row.ID {
			s.loaded.Branches[i] = row
			break
		}
	}
	if err := s.store.UpsertGameBranch(ctx, &row); err != nil {
		return err
	}
	s.loaded.Game.PGNSnapshot = s.exportPGNUnlocked()
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	return s.store.SaveGame(ctx, &s.loaded.Game)
}