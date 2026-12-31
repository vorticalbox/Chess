package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/corentings/chess/v3"
)

var _ OpponentEngine = (*FakeOpponentEngine)(nil)

// FakeOpponentEngine is a deterministic, in-process OpponentEngine double.
// It validates chess rules with corentings/chess/v3, never mutates caller
// positions, and never spawns a subprocess.
type FakeOpponentEngine struct {
	mu      sync.Mutex
	closed     bool
	configured bool
	lastCfg    OpponentConfig
}

// NewFakeOpponentEngine returns an open fake opponent engine.
func NewFakeOpponentEngine() *FakeOpponentEngine {
	return &FakeOpponentEngine{}
}

// Configure stores cfg for later PlayMove calls that pass a nil config.
func (e *FakeOpponentEngine) Configure(ctx context.Context, cfg OpponentConfig) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return err
	}
	e.lastCfg = cfg
	e.configured = true
	return nil
}

// PlayMove returns a deterministic legal reply. A nil cfg uses the last
// Configure result. The chosen move is always legal in pos.
func (e *FakeOpponentEngine) PlayMove(ctx context.Context, pos *chess.Position, cfg *OpponentConfig) (OpponentMoveResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return OpponentMoveResult{}, err
	}
	// A nil cfg uses the last Configure result. Strength settings do not
	// change the fake's deterministic first-legal-move reply.
	if cfg == nil && !e.configured {
		return OpponentMoveResult{}, errors.New("opponent engine is not configured")
	}
	if cfg != nil {
		e.lastCfg = *cfg
		e.configured = true
	}

	clone, err := fakeClonePosition(pos)
	if err != nil {
		return OpponentMoveResult{}, err
	}
	legal := clone.LegalMoves()
	if len(legal) == 0 {
		return OpponentMoveResult{}, errors.New("no legal moves")
	}

	move := legal[0]
	if !clone.IsLegal(move) {
		return OpponentMoveResult{}, fmt.Errorf("illegal move %s", fakeMoveLabel(clone, move))
	}
	next := clone.Update(move)
	score := fakeBoardScore(next)
	return OpponentMoveResult{
		Move:       &move,
		ScoreWhite: &score,
	}, nil
}

// Close marks the fake engine closed. Repeated calls are safe no-ops.
func (e *FakeOpponentEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	return nil
}

func (e *FakeOpponentEngine) guard(ctx context.Context) error {
	if e.closed {
		return ErrEngineClosed
	}
	if ctx == nil {
		return errors.New("nil context")
	}
	return ctx.Err()
}
