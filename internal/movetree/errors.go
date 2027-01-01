package movetree

import "errors"

var (
	ErrCannotDeleteMain = errors.New("movetree: cannot delete main branch")
	ErrForkLimit        = errors.New("movetree: at most 20 forks per game")
	ErrInvalidBranch    = errors.New("movetree: invalid branch")
	ErrInvalidForkPly   = errors.New("movetree: invalid fork ply")
	ErrIllegalSeedMove  = errors.New("movetree: illegal seed move")
)