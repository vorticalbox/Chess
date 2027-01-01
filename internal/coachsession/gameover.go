package coachsession

import (
	"context"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// applyAutomaticDrawClaims completes the game when claimable threefold or
// fifty-move conditions are met after evaluateOutcome on the chess.Game.
func (s *ChessCoachSession) applyAutomaticDrawClaims() bool {
	if s.chessGame == nil || s.chessGame.Outcome() != chess.NoOutcome {
		return s.chessGame != nil && s.chessGame.Outcome() != chess.NoOutcome
	}
	for _, method := range s.chessGame.EligibleDraws() {
		switch method {
		case chess.ThreefoldRepetition, chess.FiftyMoveRule:
			if err := s.chessGame.Draw(method); err == nil {
				return true
			}
		}
	}
	return s.chessGame.Outcome() != chess.NoOutcome
}

func (s *ChessCoachSession) syncCompletionFromChess(ctx context.Context) {
	if s.chessGame == nil {
		return
	}
	outcome := s.chessGame.Outcome()
	if outcome == chess.NoOutcome {
		return
	}
	result := outcome.String()
	term := terminationFromMethod(s.chessGame.Method())
	if !s.onMainlineBranch() {
		s.sandboxFinished = true
		_ = s.persistForkOutcomeLocked(ctx, result, term)
		return
	}
	s.loaded.Game.Status = coachstore.GameStatusCompleted
	s.loaded.Game.Result = &result
	s.loaded.Game.Termination = &term
}

func terminationFromMethod(method chess.Method) string {
	switch method {
	case chess.Checkmate:
		return "checkmate"
	case chess.Stalemate:
		return "stalemate"
	case chess.InsufficientMaterial:
		return "insufficient_material"
	case chess.ThreefoldRepetition:
		return "threefold"
	case chess.FivefoldRepetition:
		return "threefold"
	case chess.FiftyMoveRule:
		return "fifty_move"
	case chess.SeventyFiveMoveRule:
		return "fifty_move"
	case chess.Resignation:
		return "resign"
	case chess.DrawOffer:
		return "draw_agreement"
	default:
		return "draw"
	}
}

func methodString(method chess.Method) string {
	switch method {
	case chess.Checkmate:
		return "checkmate"
	case chess.Stalemate:
		return "stalemate"
	case chess.InsufficientMaterial:
		return "insufficient_material"
	case chess.ThreefoldRepetition:
		return "threefold"
	case chess.FivefoldRepetition:
		return "fivefold"
	case chess.FiftyMoveRule:
		return "fifty_move"
	case chess.SeventyFiveMoveRule:
		return "seventyfive_move"
	default:
		return ""
	}
}