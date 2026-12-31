package engine

import (
	"context"

	"github.com/corentings/chess/v3"
)

// AnalysisEngine is the full-strength, concurrency-safe analysis contract.
// Implementations must not mutate caller positions. After Close, methods
// return ErrEngineClosed.
type AnalysisEngine interface {
	Name() string
	TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]EngineLine, error)
	EvaluateMove(ctx context.Context, pos *chess.Position, move *chess.Move, nodes int) (EngineLine, error)
	// EvaluateBoard returns a White-POV packed score plus terminal status
	// when the game is over.
	EvaluateBoard(ctx context.Context, pos *chess.Position, nodes int) (BoardEval, error)
	// NullMoveThreat returns nil, nil when the side to move is in check or
	// the flipped / post-null-move FEN is invalid.
	NullMoveThreat(ctx context.Context, pos *chess.Position, nodes int) (*EngineLine, error)
	Close() error
}

// OpponentEngine is the strength-limited, concurrency-safe opponent contract.
// PlayMove with a nil cfg uses the last Configure result. Implementations
// must not mutate caller positions. After Close, methods return
// ErrEngineClosed.
type OpponentEngine interface {
	Configure(ctx context.Context, cfg OpponentConfig) error
	PlayMove(ctx context.Context, pos *chess.Position, cfg *OpponentConfig) (OpponentMoveResult, error)
	Close() error
}
