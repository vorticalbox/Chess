package coachsession

import (
	"context"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// Undo rewinds the last human/engine pair or a single human ply and trims SQLite.
func (s *ChessCoachSession) Undo(ctx context.Context, generation int64) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		return Status{}, err
	}
	if !s.undoEnabled() {
		return Status{}, ErrUndoNotAllowed
	}
	if len(s.history) == 0 {
		return Status{}, ErrUndoNotAllowed
	}

	remove := 1
	if len(s.history) >= 2 {
		branch := activeBranch(s.loaded)
		startFEN := branch.StartFEN
		if startFEN == "" {
			startFEN = coachstore.StandardStartFEN
		}
		pos, _ := chess.ParseFEN(startFEN)
		codec := chess.UCI()
		for i := 0; i < len(s.history)-1; i++ {
			move, _ := codec.Decode(pos, s.history[i])
			pos = pos.Update(move)
		}
		lastMover := pos.Turn()
		if lastMover != s.humanColor {
			pos2, _ := chess.ParseFEN(startFEN)
			for i := 0; i < len(s.history)-2; i++ {
				move, _ := codec.Decode(pos2, s.history[i])
				pos2 = pos2.Update(move)
			}
			if pos2.Turn() == s.humanColor {
				remove = 2
			}
		}
	}

	newLen := len(s.history) - remove
	minLen := s.activeForkPly()
	if newLen < minLen {
		newLen = minLen
		remove = len(s.history) - newLen
		if remove <= 0 {
			return Status{}, ErrUndoNotAllowed
		}
	}
	if newLen < 0 {
		return Status{}, ErrUndoNotAllowed
	}
	s.history = s.history[:newLen]
	s.humanMoveCount = countHumanPlies(s.history, s.humanColor, s.gameStartFEN())

	game, err := buildChessGame(s.gameStartFEN(), s.history)
	if err != nil {
		return Status{}, err
	}
	s.chessGame = game

	gameID := s.loaded.Game.ID
	newLength := int64(newLen)
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	if err := s.store.DeleteChatMessagesAfterPly(ctx, gameID, branchID, newLength); err != nil {
		return Status{}, err
	}
	if err := s.store.DeletePlanBranchesAfterPly(ctx, gameID, branchID, newLength); err != nil {
		return Status{}, err
	}
	if err := s.store.DeleteCoachingMetricsAfterPly(ctx, gameID, branchID, newLength); err != nil {
		return Status{}, err
	}

	filteredChat := s.loaded.Chat[:0]
	for _, msg := range s.loaded.Chat {
		if msg.BranchID != branchID || msg.PlyIndex <= newLength {
			filteredChat = append(filteredChat, msg)
		}
	}
	s.loaded.Chat = filteredChat

	filteredPlans := s.loaded.Plans[:0]
	for _, p := range s.loaded.Plans {
		if p.BranchID != branchID || p.PlyIndex <= newLength {
			filteredPlans = append(filteredPlans, p)
		}
	}
	s.loaded.Plans = filteredPlans

	filteredMetrics := s.metrics[:0]
	for _, m := range s.metrics {
		mBranch := metricBranchID(m)
		if mBranch != branchID || m.Ply == nil || *m.Ply <= newLength {
			filteredMetrics = append(filteredMetrics, m)
		}
	}
	s.metrics = filteredMetrics

	if err := s.persistBranchAndGame(ctx); err != nil {
		return Status{}, err
	}
	s.bumpGeneration()
	if err := s.persistPositionDivider(ctx); err != nil {
		return Status{}, err
	}
	return s.statusSnapshot(ctx)
}