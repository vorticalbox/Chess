package coachsession

import "errors"

var (
	// ErrStaleGeneration is returned when a mutating request carries an outdated
	// generation counter.
	ErrStaleGeneration = errors.New("stale generation")
	// ErrGameCompleted is returned when play is attempted on a finished game.
	ErrGameCompleted = errors.New("game completed")
	// ErrIllegalMove is returned when a move is not legal in the current position.
	ErrIllegalMove = errors.New("illegal move")
	// ErrUndoNotAllowed is returned when undo preconditions are not met.
	ErrUndoNotAllowed = errors.New("undo not allowed")
	// ErrNoActiveGame is returned when the session has no loaded game.
	ErrNoActiveGame = errors.New("no active game")
)