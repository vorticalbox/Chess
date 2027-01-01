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
	// ErrNotHumanTurn is returned when plan check is attempted off-turn.
	ErrNotHumanTurn = errors.New("not human turn")
	// ErrInvalidPlanLength is returned when a plan check has zero or more than eight plies.
	ErrInvalidPlanLength = errors.New("invalid plan length")
	// ErrPlanTooManyPlies is returned when a planning prefix exceeds eight plies.
	ErrPlanTooManyPlies = errors.New("plan too many plies")
	// ErrPlanGameAlreadyOver is returned when planning continues past a terminal position.
	ErrPlanGameAlreadyOver = errors.New("plan cannot continue after the game is over")
	// ErrUnknownPlanID is returned when plan coaching references a missing cache entry.
	ErrUnknownPlanID = errors.New("unknown plan_id")
	// ErrInvalidPlanCoachLevel is returned for an invalid plan coaching level.
	ErrInvalidPlanCoachLevel = errors.New("invalid plan coach level")
	// ErrInvalidHintLevel is returned when hint level is out of range.
	ErrInvalidHintLevel = errors.New("invalid hint level")
	// ErrMismatchedFEN is returned when a request FEN does not match the live board.
	ErrMismatchedFEN = errors.New("fen mismatch")
	// ErrForkLimit is returned when a game already has 20 sandbox forks.
	ErrForkLimit = errors.New("at most 20 forks per game")
	// ErrSandboxFinished is returned when mutating a completed sandbox fork.
	ErrSandboxFinished = errors.New("sandbox fork is finished")
	// ErrInvalidBranch is returned for unknown or disallowed branch ids.
	ErrInvalidBranch = errors.New("invalid branch")
	// ErrInvalidForkPly is returned when ply_index is out of range on the parent branch.
	ErrInvalidForkPly = errors.New("invalid fork ply")
	// ErrMissingParentBranchID is returned when fork requests omit parent_branch_id.
	ErrMissingParentBranchID = errors.New("parent_branch_id is required")
)
