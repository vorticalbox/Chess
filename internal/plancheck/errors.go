package plancheck

import "errors"

var (
	// ErrEmptyPlan is returned when uciMoves is empty.
	ErrEmptyPlan = errors.New("plan must include at least one move")
	// ErrTooManyPlies is returned when len(uciMoves) > 8.
	ErrTooManyPlies = errors.New("plan cannot exceed 8 plies")
	// ErrIllegalMove is returned when a plan move is illegal on the planning board.
	ErrIllegalMove = errors.New("illegal plan move")
	// ErrGameAlreadyOver is returned when a move is played after the board is terminal.
	ErrGameAlreadyOver = errors.New("plan cannot continue after the game is over")
)
