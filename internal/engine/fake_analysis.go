package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/corentings/chess/v3"
)

var _ AnalysisEngine = (*FakeAnalysisEngine)(nil)

// FakeAnalysisEngine is a deterministic, in-process AnalysisEngine double.
// It validates chess rules with corentings/chess/v3, never mutates caller
// positions, and never spawns a subprocess.
type FakeAnalysisEngine struct {
	mu     sync.Mutex
	closed bool
}

// NewFakeAnalysisEngine returns an open fake analysis engine.
func NewFakeAnalysisEngine() *FakeAnalysisEngine {
	return &FakeAnalysisEngine{}
}

// Name returns the fake analysis engine identifier.
func (e *FakeAnalysisEngine) Name() string {
	return "FakeAnalysisEngine"
}

// TopMoves returns up to k legal moves with deterministic canned scores.
func (e *FakeAnalysisEngine) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return nil, err
	}
	clone, err := fakeClonePosition(pos)
	if err != nil {
		return nil, err
	}
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}

	legal := clone.LegalMoves()
	if k > len(legal) {
		k = len(legal)
	}
	budget := fakeNodeBudget(nodes, DefaultAnalysisNodes)
	lines := make([]EngineLine, 0, k)
	for i := 0; i < k; i++ {
		line, err := fakeEngineLine(clone, legal[i], i, budget)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// EvaluateMove validates move legality and returns a deterministic canned line.
func (e *FakeAnalysisEngine) EvaluateMove(ctx context.Context, pos *chess.Position, move *chess.Move, nodes int) (EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return EngineLine{}, err
	}
	clone, err := fakeClonePosition(pos)
	if err != nil {
		return EngineLine{}, err
	}
	if move == nil {
		return EngineLine{}, errors.New("nil move")
	}
	if !clone.IsLegal(*move) {
		return EngineLine{}, fmt.Errorf("illegal move %s", fakeMoveLabel(clone, *move))
	}

	legal := clone.LegalMoves()
	rank := 0
	chosen := *move
	for i, candidate := range legal {
		if candidate.From() == move.From() && candidate.To() == move.To() && candidate.Promotion() == move.Promotion() {
			rank = i
			chosen = candidate
			break
		}
	}
	return fakeEngineLine(clone, chosen, rank, fakeNodeBudget(nodes, DefaultAnalysisNodes))
}

// EvaluateBoard returns a White-POV canned score and terminal status from Go rules.
func (e *FakeAnalysisEngine) EvaluateBoard(ctx context.Context, pos *chess.Position, _ int) (BoardEval, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return BoardEval{}, err
	}
	clone, err := fakeClonePosition(pos)
	if err != nil {
		return BoardEval{}, err
	}

	outcome := clone.Outcome()
	eval := BoardEval{
		Score:    fakeBoardScore(clone),
		Terminal: outcome != chess.NoOutcome,
		Outcome:  outcome,
		Method:   clone.Method(),
	}
	return eval, nil
}

// NullMoveThreat returns nil, nil when the side to move is in check or the
// post-null-move position is invalid. Otherwise it returns a deterministic
// canned threat line for the opponent.
func (e *FakeAnalysisEngine) NullMoveThreat(ctx context.Context, pos *chess.Position, nodes int) (*EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return nil, err
	}
	clone, err := fakeClonePosition(pos)
	if err != nil {
		return nil, err
	}
	if clone.IsCheck() {
		return nil, nil
	}

	flipped := clone.Update(chess.NewNullMove())
	if !fakeFlippedPositionValid(flipped) {
		return nil, nil
	}

	legal := flipped.LegalMoves()
	if len(legal) == 0 {
		return nil, nil
	}
	line, err := fakeEngineLine(flipped, legal[0], 0, fakeNodeBudget(nodes, DefaultNullMoveNodes))
	if err != nil {
		return nil, err
	}
	return &line, nil
}

// Close marks the fake engine closed. Repeated calls are safe no-ops.
func (e *FakeAnalysisEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	return nil
}

func (e *FakeAnalysisEngine) guard(ctx context.Context) error {
	if e.closed {
		return ErrEngineClosed
	}
	if ctx == nil {
		return errors.New("nil context")
	}
	return ctx.Err()
}

func fakeClonePosition(pos *chess.Position) (*chess.Position, error) {
	if pos == nil {
		return nil, errors.New("nil position")
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		return nil, fmt.Errorf("invalid position: %w", err)
	}
	return clone, nil
}

func fakeNodeBudget(nodes, fallback int) int {
	if nodes <= 0 {
		return fallback
	}
	return nodes
}

func fakeEngineLine(pos *chess.Position, move chess.Move, rank int, nodes int) (EngineLine, error) {
	uci, err := chess.UCI().Encode(pos, move)
	if err != nil {
		return EngineLine{}, err
	}
	san, err := chess.SAN().Encode(pos, move)
	if err != nil {
		return EngineLine{}, err
	}
	score := fakeCP(30 - rank*10)
	return EngineLine{
		Score:      score,
		ScoreWhite: fakeWhitePOV(score, pos.Turn()),
		Depth:      1,
		Nodes:      nodes,
		Bound:      BoundExact,
		PV:         []string{uci},
		SAN:        []string{san},
	}, nil
}

func fakeBoardScore(pos *chess.Position) PackedScore {
	switch pos.Outcome() {
	case chess.WhiteWon:
		return fakeMate(1)
	case chess.BlackWon:
		return fakeMate(-1)
	case chess.Draw:
		return fakeCP(0)
	default:
		return fakeCP(0)
	}
}

func fakeCP(n int) PackedScore {
	cp := n
	return PackedScore{CP: &cp}
}

func fakeMate(n int) PackedScore {
	mate := n
	return PackedScore{Mate: &mate}
}

func fakeWhitePOV(score PackedScore, turn chess.Color) PackedScore {
	if turn == chess.White {
		return fakeCopyScore(score)
	}
	if score.Mate != nil {
		return fakeMate(-*score.Mate)
	}
	if score.CP != nil {
		return fakeCP(-*score.CP)
	}
	return PackedScore{}
}

func fakeCopyScore(score PackedScore) PackedScore {
	if score.Mate != nil {
		return fakeMate(*score.Mate)
	}
	if score.CP != nil {
		return fakeCP(*score.CP)
	}
	return PackedScore{}
}

func fakeFlippedPositionValid(flipped *chess.Position) bool {
	if flipped == nil {
		return false
	}
	parsed, err := chess.ParseFEN(flipped.FEN())
	if err != nil {
		return false
	}
	setup := parsed.Setup().SwapTurn()
	other, err := chess.NewPosition(setup)
	if err != nil {
		return false
	}
	return !other.IsCheck()
}

func fakeMoveLabel(pos *chess.Position, move chess.Move) string {
	if uci, err := chess.UCI().Encode(pos, move); err == nil && uci != "" {
		return uci
	}
	return move.String()
}
