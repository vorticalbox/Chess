package engine

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine/uci"
)

var _ AnalysisEngine = (*StockfishAnalysisEngine)(nil)

const analysisEngineRole = "analysis"

// StockfishAnalysisEngine is the full-strength AnalysisEngine backed by a
// Stockfish UCI subprocess. Public methods are mutex-serialized, operate on
// FEN clones of caller positions, and recover once from crash or hang via
// engineProcess. After Close, methods return ErrEngineClosed and recovery
// does not respawn.
type StockfishAnalysisEngine struct {
	mu     sync.Mutex
	proc   *engineProcess
	name   string
	closed bool
}

// NewStockfishAnalysisEngine resolves Stockfish with FindStockfish and
// starts a dedicated analysis subprocess.
func NewStockfishAnalysisEngine(explicit string) (*StockfishAnalysisEngine, error) {
	path, err := FindStockfish(explicit)
	if err != nil {
		return nil, err
	}
	return startStockfishAnalysisEngine(newEngineProcess(path, analysisEngineRole))
}

func startStockfishAnalysisEngine(proc *engineProcess) (*StockfishAnalysisEngine, error) {
	if proc == nil {
		return nil, fmt.Errorf("analysis engine process is required")
	}
	engine := &StockfishAnalysisEngine{
		proc: proc,
		name: "Stockfish",
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultEngineCallTimeout)
	defer cancel()
	if err := proc.Start(ctx); err != nil {
		_ = proc.Close()
		return nil, err
	}
	if err := engine.captureName(ctx); err != nil {
		_ = proc.Close()
		return nil, err
	}
	return engine, nil
}

func (e *StockfishAnalysisEngine) captureName(ctx context.Context) error {
	return e.proc.Do(ctx, func(_ context.Context, client *uci.Client) error {
		if name := strings.TrimSpace(client.HandshakeInfo().Name); name != "" {
			e.name = name
		}
		return nil
	})
}

// Name returns the engine identifier from the UCI handshake when available.
func (e *StockfishAnalysisEngine) Name() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.name == "" {
		return "Stockfish"
	}
	return e.name
}

// TopMoves returns up to k MultiPV lines for pos. nodes <= 0 uses
// DefaultAnalysisNodes. The caller position is never mutated.
func (e *StockfishAnalysisEngine) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return nil, err
	}
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	legal := clone.LegalMoves()
	if len(legal) == 0 {
		return []EngineLine{}, nil
	}
	if k > len(legal) {
		k = len(legal)
	}

	result, err := e.searchLocked(ctx, clone, k, analysisNodeBudget(nodes), nil)
	if err != nil {
		return nil, err
	}
	return engineLinesFromSearch(clone, result, k)
}

// EvaluateMove scores one legal move from pos. nodes <= 0 uses
// DefaultAnalysisNodes. The caller position is never mutated.
func (e *StockfishAnalysisEngine) EvaluateMove(ctx context.Context, pos *chess.Position, move *chess.Move, nodes int) (EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return EngineLine{}, err
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return EngineLine{}, err
	}
	if move == nil {
		return EngineLine{}, fmt.Errorf("nil move")
	}
	if !clone.IsLegal(*move) {
		return EngineLine{}, fmt.Errorf("illegal move %s", moveLabel(clone, *move))
	}
	uciMove, err := chess.UCI().Encode(clone, *move)
	if err != nil {
		return EngineLine{}, fmt.Errorf("encode move: %w", err)
	}

	result, err := e.searchLocked(ctx, clone, 1, analysisNodeBudget(nodes), []string{uciMove})
	if err != nil {
		return EngineLine{}, err
	}
	lines, err := engineLinesFromSearch(clone, result, 1)
	if err != nil {
		return EngineLine{}, err
	}
	if len(lines) == 0 {
		return EngineLine{}, fmt.Errorf("engine returned no line for move %s", uciMove)
	}
	return lines[0], nil
}

// EvaluateBoard returns a White-POV packed score and terminal status.
// Finished positions are scored from Go chess rules. nodes <= 0 uses
// DefaultAnalysisNodes. The caller position is never mutated.
func (e *StockfishAnalysisEngine) EvaluateBoard(ctx context.Context, pos *chess.Position, nodes int) (BoardEval, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return BoardEval{}, err
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return BoardEval{}, err
	}

	eval := boardStatus(clone)
	if eval.Terminal {
		eval.Score = terminalWhiteScore(clone)
		return eval, nil
	}

	result, err := e.searchLocked(ctx, clone, 1, analysisNodeBudget(nodes), nil)
	if err != nil {
		return BoardEval{}, err
	}
	lines, err := engineLinesFromSearch(clone, result, 1)
	if err != nil {
		return BoardEval{}, err
	}
	if len(lines) == 0 {
		return BoardEval{}, fmt.Errorf("engine returned no evaluation")
	}
	eval.Score = lines[0].ScoreWhite
	return eval, nil
}

// NullMoveThreat searches the opponent's reply after a null move.
// It returns nil, nil when skipNullMoveThreat reports an in-check side to
// move or an invalid flipped FEN. nodes <= 0 uses DefaultNullMoveNodes.
// The caller position is never mutated.
func (e *StockfishAnalysisEngine) NullMoveThreat(ctx context.Context, pos *chess.Position, nodes int) (*EngineLine, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.guard(ctx); err != nil {
		return nil, err
	}

	flipped, skip, err := nullMoveSearchPosition(pos)
	if err != nil {
		return nil, err
	}
	if skip {
		return nil, nil
	}

	result, err := e.searchLocked(ctx, flipped, 1, nullMoveNodeBudget(nodes), nil)
	if err != nil {
		return nil, err
	}
	lines, err := engineLinesFromSearch(flipped, result, 1)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, nil
	}
	line := lines[0]
	return &line, nil
}

// Close shuts down the Stockfish subprocess. Repeated calls are safe.
// After Close, recovery must not respawn.
func (e *StockfishAnalysisEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	if e.proc == nil {
		return nil
	}
	return e.proc.Close()
}

func (e *StockfishAnalysisEngine) guard(ctx context.Context) error {
	if e.closed {
		return ErrEngineClosed
	}
	if ctx == nil {
		return fmt.Errorf("nil context")
	}
	return ctx.Err()
}

func (e *StockfishAnalysisEngine) searchLocked(ctx context.Context, pos *chess.Position, multiPV, nodes int, searchMoves []string) (uci.SearchResult, error) {
	var result uci.SearchResult
	err := e.proc.Do(ctx, func(callCtx context.Context, client *uci.Client) error {
		if name := strings.TrimSpace(client.HandshakeInfo().Name); name != "" {
			e.name = name
		}
		if err := client.SetOption("MultiPV", strconv.Itoa(multiPV)); err != nil {
			return err
		}
		if err := client.PositionFEN(pos.FEN()); err != nil {
			return err
		}
		got, err := client.Go(callCtx, uci.GoParams{
			Nodes:       nodes,
			SearchMoves: searchMoves,
		})
		if err != nil {
			return err
		}
		result = got
		return nil
	})
	return result, err
}

func analysisNodeBudget(nodes int) int {
	if nodes <= 0 {
		return DefaultAnalysisNodes
	}
	return nodes
}

func nullMoveNodeBudget(nodes int) int {
	if nodes <= 0 {
		return DefaultNullMoveNodes
	}
	return nodes
}

func boardStatus(pos *chess.Position) BoardEval {
	outcome := pos.Outcome()
	return BoardEval{
		Terminal: outcome != chess.NoOutcome,
		Outcome:  outcome,
		Method:   pos.Method(),
	}
}

func terminalWhiteScore(pos *chess.Position) PackedScore {
	switch pos.Outcome() {
	case chess.WhiteWon:
		return MateScore(1)
	case chess.BlackWon:
		return MateScore(-1)
	default:
		return CPScore(0)
	}
}

func engineLinesFromSearch(pos *chess.Position, result uci.SearchResult, limit int) ([]EngineLine, error) {
	infos := result.Lines
	if limit > 0 && len(infos) > limit {
		infos = infos[:limit]
	}
	if len(infos) == 0 && result.BestMove.Move != "" && result.BestMove.Move != "(none)" {
		infos = []uci.Info{{
			MultiPV: 1,
			Bound:   uci.BoundExact,
			PV:      []string{result.BestMove.Move},
		}}
	}

	lines := make([]EngineLine, 0, len(infos))
	for _, info := range infos {
		line, err := engineLineFromInfo(pos, info)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func engineLineFromInfo(pos *chess.Position, info uci.Info) (EngineLine, error) {
	score := PackScore(info.ScoreCP, info.ScoreMate)
	bound := info.Bound
	if bound == "" {
		bound = BoundExact
	}
	pv := append([]string{}, info.PV...)
	san, err := sanFromPV(pos, pv)
	if err != nil {
		return EngineLine{}, err
	}
	return EngineLine{
		Score:      score,
		ScoreWhite: WhitePOV(score, pos.Turn()),
		Depth:      info.Depth,
		Nodes:      info.Nodes,
		Bound:      bound,
		PV:         pv,
		SAN:        san,
	}, nil
}

func sanFromPV(pos *chess.Position, pv []string) ([]string, error) {
	if len(pv) == 0 {
		return []string{}, nil
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	uciCodec := chess.UCI()
	sanCodec := chess.SAN()
	out := make([]string, 0, len(pv))
	for i, uciMove := range pv {
		move, err := uciCodec.Decode(clone, uciMove)
		if err != nil {
			return nil, fmt.Errorf("pv %d %q: %w", i, uciMove, err)
		}
		san, err := sanCodec.Encode(clone, move)
		if err != nil {
			return nil, fmt.Errorf("san %d %q: %w", i, uciMove, err)
		}
		out = append(out, san)
		clone = clone.Update(move)
	}
	return out, nil
}

func moveLabel(pos *chess.Position, move chess.Move) string {
	if uciMove, err := chess.UCI().Encode(pos, move); err == nil && uciMove != "" {
		return uciMove
	}
	return move.String()
}
