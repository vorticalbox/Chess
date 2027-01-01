package coachsession

import (
	"context"
	"math"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

// Resign completes the active game for the opponent's win.
func (s *ChessCoachSession) Resign(ctx context.Context, generation int64) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return Status{}, ErrStaleGeneration
	}
	if !s.isActive() {
		return Status{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		return Status{}, err
	}
	if !s.onMainlineBranch() {
		var result string
		if s.humanColor == chess.White {
			result = "0-1"
		} else {
			result = "1-0"
		}
		term := "resign"
		s.sandboxFinished = true
		if err := s.persistForkOutcomeLocked(ctx, result, term); err != nil {
			return Status{}, err
		}
		s.bumpGeneration()
		s.clearChatContext()
		return s.statusSnapshot(ctx)
	}
	var result string
	if s.humanColor == chess.White {
		result = "0-1"
	} else {
		result = "1-0"
	}
	term := "resign"
	s.loaded.Game.Status = coachstore.GameStatusCompleted
	s.loaded.Game.Result = &result
	s.loaded.Game.Termination = &term
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	s.loaded.Game.PGNSnapshot = s.exportPGNUnlocked()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return Status{}, err
	}
	s.bumpGeneration()
	s.clearChatContext()
	return s.statusSnapshot(ctx)
}

// Draw claims automatic draw rules or evaluates mutual agreement.
func (s *ChessCoachSession) Draw(ctx context.Context, generation int64) (DrawResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return DrawResult{}, ErrStaleGeneration
	}
	if !s.isActive() {
		return DrawResult{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		return DrawResult{}, err
	}
	pos := s.currentPosition()
	for _, method := range s.chessGame.EligibleDraws() {
		switch method {
		case chess.ThreefoldRepetition, chess.FiftyMoveRule, chess.InsufficientMaterial:
			if err := s.chessGame.Draw(method); err == nil {
				s.syncCompletionFromChess(ctx)
				if s.onMainlineBranch() {
					s.loaded.Game.PGNSnapshot = s.exportPGNUnlocked()
					s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
					if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
						return DrawResult{}, err
					}
				}
				s.bumpGeneration()
				s.clearChatContext()
				st, err := s.statusSnapshot(ctx)
				return DrawResult{Accepted: true, Status: st}, err
			}
		}
	}
	if s.plyCount() < 20 {
		st, err := s.statusSnapshot(ctx)
		return DrawResult{Accepted: false, Status: st}, err
	}
	ev, err := s.analysis.EvaluateBoard(ctx, pos, engine.DefaultAnalysisNodes)
	if err != nil {
		return DrawResult{}, err
	}
	cp := 0
	if ev.Score.CP != nil {
		cp = int(math.Abs(float64(*ev.Score.CP)))
	}
	if ev.Score.Mate != nil || cp > 50 {
		st, err := s.statusSnapshot(ctx)
		return DrawResult{Accepted: false, Status: st}, err
	}
	result := "1/2-1/2"
	term := "draw_agreement"
	if !s.onMainlineBranch() {
		s.sandboxFinished = true
		if err := s.persistForkOutcomeLocked(ctx, result, term); err != nil {
			return DrawResult{}, err
		}
		s.bumpGeneration()
		s.clearChatContext()
		st, err := s.statusSnapshot(ctx)
		return DrawResult{Accepted: true, Status: st}, err
	}
	s.loaded.Game.Status = coachstore.GameStatusCompleted
	s.loaded.Game.Result = &result
	s.loaded.Game.Termination = &term
	s.loaded.Game.UpdatedAt = coachstore.NowTimestamp()
	s.loaded.Game.PGNSnapshot = s.exportPGNUnlocked()
	if err := s.store.SaveGame(ctx, &s.loaded.Game); err != nil {
		return DrawResult{}, err
	}
	s.bumpGeneration()
	s.clearChatContext()
	st, err := s.statusSnapshot(ctx)
	return DrawResult{Accepted: true, Status: st}, err
}