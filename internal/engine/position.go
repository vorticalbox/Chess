package engine

import (
	"github.com/corentings/chess/v3"
)

// skipNullMoveThreat reports whether NullMoveThreat must return nil, nil
// without sending a position to Stockfish.
//
// Skip when:
//  1. the side to move is in check, or
//  2. the post-null-move / flipped position is invalid: its FEN fails
//     ParseFEN, ValidatePosition rejects it, or the new side to move is
//     in check.
//
// The caller position is never mutated. clonePosition snapshots via ParseFEN.
func skipNullMoveThreat(pos *chess.Position) (bool, error) {
	clone, err := clonePosition(pos)
	if err != nil {
		return false, err
	}
	if clone.IsCheck() {
		return true, nil
	}

	flipped := clone.Update(chess.NewNullMove())
	if flipped == nil {
		return true, nil
	}
	parsed, err := chess.ParseFEN(flipped.FEN())
	if err != nil {
		return true, nil
	}
	if err := ValidatePosition(parsed); err != nil {
		return true, nil
	}
	// A legal pass cannot leave the new side to move in check. That FEN is
	// invalid for NullMoveThreat even when ParseFEN accepts it.
	if parsed.IsCheck() {
		return true, nil
	}
	return false, nil
}

// nullMoveSearchPosition clones pos and returns the flipped position that
// NullMoveThreat should search. skip is true when the search must be omitted.
func nullMoveSearchPosition(pos *chess.Position) (flipped *chess.Position, skip bool, err error) {
	skip, err = skipNullMoveThreat(pos)
	if err != nil || skip {
		return nil, skip, err
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, false, err
	}
	flipped = clone.Update(chess.NewNullMove())
	if flipped == nil {
		return nil, true, nil
	}
	parsed, err := chess.ParseFEN(flipped.FEN())
	if err != nil {
		return nil, true, nil
	}
	return parsed, false, nil
}
