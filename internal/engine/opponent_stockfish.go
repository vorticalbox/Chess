package engine

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"strconv"
	"sync"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine/uci"
)

const (
	// defaultOpponentSkill is applied when SkillLevel is unset so a previous
	// beginner Skill Level 0 cannot stick after switching presets.
	defaultOpponentSkill = 20

	// defaultOpponentNodes bounds club+ searches that omit both depth and nodes.
	defaultOpponentNodes = DefaultAnalysisNodes

	// reasonableSoftPickWindowCP drops MultiPV candidates this far below the
	// best remaining score when a closer alternative exists.
	reasonableSoftPickWindowCP = 400
)

var _ OpponentEngine = (*StockfishOpponentEngine)(nil)

// StockfishOpponentEngine is the strength-limited Stockfish opponent.
// Configure and PlayMove are serialized by an internal mutex. Caller
// positions are never mutated. After Close, methods return ErrEngineClosed
// and the subprocess is not respawned.
type StockfishOpponentEngine struct {
	mu      sync.Mutex
	proc    *engineProcess
	last    OpponentConfig
	hasLast bool
	closed  bool
	rng     *rand.Rand
}

// NewStockfishOpponentEngine wraps the Stockfish binary at path. The child
// process starts on the first Configure or PlayMove call.
func NewStockfishOpponentEngine(path string) *StockfishOpponentEngine {
	e := &StockfishOpponentEngine{
		proc: newEngineProcess(path, "opponent"),
	}
	e.proc.setRecoverHook(e.reapplyOpponentConfig)
	return e
}

// Configure stores cfg and applies the matching UCI strength options.
func (e *StockfishOpponentEngine) Configure(ctx context.Context, cfg OpponentConfig) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrEngineClosed
	}
	stored := cloneOpponentConfig(cfg)
	e.last = stored
	e.hasLast = true
	e.proc.setLastOpponentConfig(stored)
	return e.proc.Do(ctx, func(callCtx context.Context, client *uci.Client) error {
		return applyOpponentOptions(callCtx, client, stored)
	})
}

// PlayMove searches pos under cfg, or under the last Configure result when
// cfg is nil. The returned move is legal in pos. ScoreWhite is the White-POV
// evaluation of the searched position. pos is never mutated.
func (e *StockfishOpponentEngine) PlayMove(ctx context.Context, pos *chess.Position, cfg *OpponentConfig) (OpponentMoveResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return OpponentMoveResult{}, ErrEngineClosed
	}

	resolved, err := e.resolvePlayConfig(cfg)
	if err != nil {
		return OpponentMoveResult{}, err
	}
	e.last = resolved
	e.hasLast = true
	e.proc.setLastOpponentConfig(resolved)

	clone, err := clonePosition(pos)
	if err != nil {
		return OpponentMoveResult{}, err
	}
	if !clone.AnyLegalMove() {
		return OpponentMoveResult{}, errors.New("no legal moves")
	}

	var result OpponentMoveResult
	err = e.proc.Do(ctx, func(callCtx context.Context, client *uci.Client) error {
		played, playErr := e.playLocked(callCtx, client, clone, resolved)
		if playErr != nil {
			return playErr
		}
		result = played
		return nil
	})
	if err != nil {
		return OpponentMoveResult{}, err
	}
	return result, nil
}

// Close shuts down the Stockfish child. Repeated calls are safe no-ops.
// After Close, Configure and PlayMove return ErrEngineClosed.
func (e *StockfishOpponentEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return e.proc.Close()
	}
	e.closed = true
	return e.proc.Close()
}

func (e *StockfishOpponentEngine) resolvePlayConfig(cfg *OpponentConfig) (OpponentConfig, error) {
	if cfg != nil {
		return cloneOpponentConfig(*cfg), nil
	}
	if !e.hasLast {
		return OpponentConfig{}, errors.New("opponent engine is not configured")
	}
	return cloneOpponentConfig(e.last), nil
}

func (e *StockfishOpponentEngine) playLocked(ctx context.Context, client *uci.Client, clone *chess.Position, cfg OpponentConfig) (OpponentMoveResult, error) {
	if err := applyOpponentOptions(ctx, client, cfg); err != nil {
		return OpponentMoveResult{}, err
	}
	if err := client.PositionFEN(clone.FEN()); err != nil {
		return OpponentMoveResult{}, err
	}

	search, err := client.Go(ctx, opponentGoParams(cfg))
	if err != nil {
		return OpponentMoveResult{}, err
	}

	uciMove, score, err := e.chooseOpponentMove(clone, cfg, search)
	if err != nil {
		return OpponentMoveResult{}, err
	}
	move, err := chess.UCI().Decode(clone, uciMove)
	if err != nil {
		return OpponentMoveResult{}, fmt.Errorf("opponent move %q: %w", uciMove, err)
	}
	if !clone.IsLegal(move) {
		return OpponentMoveResult{}, fmt.Errorf("opponent returned illegal move %q", uciMove)
	}

	white := WhitePOV(score, clone.Turn())
	return OpponentMoveResult{
		Move:       &move,
		ScoreWhite: &white,
	}, nil
}

func (e *StockfishOpponentEngine) chooseOpponentMove(clone *chess.Position, cfg OpponentConfig, search uci.SearchResult) (string, PackedScore, error) {
	cands := legalSearchCandidates(clone, search)
	if cfg.SoftPick && len(cands) > 0 {
		picked, err := sampleSoftPick(cands, softPickTemperature(cfg), e.softPickRNG(clone))
		if err != nil {
			return "", PackedScore{}, err
		}
		return picked.uci, picked.score, nil
	}

	best := search.BestMove.Move
	if best == "" || best == "(none)" {
		if len(cands) == 0 {
			return "", PackedScore{}, errors.New("engine returned no move")
		}
		return cands[0].uci, cands[0].score, nil
	}
	score := PackedScore{}
	for _, cand := range cands {
		if cand.uci == best {
			score = cand.score
			break
		}
	}
	if score.CP == nil && score.Mate == nil && len(search.Lines) > 0 {
		score = PackScore(search.Lines[0].ScoreCP, search.Lines[0].ScoreMate)
	}
	if score.CP == nil && score.Mate == nil {
		score = CPScore(0)
	}
	return best, score, nil
}

func (e *StockfishOpponentEngine) softPickRNG(pos *chess.Position) *rand.Rand {
	if e.rng != nil {
		return e.rng
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(pos.FEN()))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(strconv.Itoa(pos.Ply())))
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

func (e *StockfishOpponentEngine) reapplyOpponentConfig(ctx context.Context, client *uci.Client, cfg *OpponentConfig) error {
	if cfg == nil {
		return nil
	}
	return applyOpponentOptions(ctx, client, *cfg)
}

func applyOpponentOptions(ctx context.Context, client *uci.Client, cfg OpponentConfig) error {
	skill := defaultOpponentSkill
	if cfg.SkillLevel != nil {
		skill = *cfg.SkillLevel
	}
	if err := client.SetOption("Skill Level", strconv.Itoa(skill)); err != nil {
		return err
	}

	limit := "false"
	if cfg.UCILimitStrength {
		limit = "true"
	}
	if err := client.SetOption("UCI_LimitStrength", limit); err != nil {
		return err
	}
	if cfg.UCILimitStrength {
		elo := clampUCIElo(client, opponentUCIElo(cfg))
		if err := client.SetOption("UCI_Elo", strconv.Itoa(elo)); err != nil {
			return err
		}
	}

	if err := client.SetOption("MultiPV", strconv.Itoa(opponentMultiPV(cfg))); err != nil {
		return err
	}
	return client.IsReady(ctx)
}

func opponentUCIElo(cfg OpponentConfig) int {
	if cfg.UCIElo != 0 {
		return cfg.UCIElo
	}
	return cfg.Elo
}

func clampUCIElo(client *uci.Client, elo int) int {
	min, max, ok := client.UCIEloRange()
	if !ok {
		return elo
	}
	if elo < min {
		return min
	}
	if elo > max {
		return max
	}
	return elo
}

func opponentMultiPV(cfg OpponentConfig) int {
	mpv := cfg.MultiPV
	if mpv <= 0 {
		mpv = 1
	}
	if cfg.SoftPick && mpv < 2 {
		return 2
	}
	return mpv
}

func opponentGoParams(cfg OpponentConfig) uci.GoParams {
	params := uci.GoParams{}
	if cfg.Depth > 0 {
		params.Depth = cfg.Depth
	}
	if cfg.Nodes > 0 {
		params.Nodes = cfg.Nodes
	}
	if params.Depth <= 0 && params.Nodes <= 0 {
		params.Nodes = defaultOpponentNodes
	}
	return params
}

func softPickTemperature(cfg OpponentConfig) int {
	if cfg.TemperatureCP > 0 {
		return cfg.TemperatureCP
	}
	return DefaultSoftPickTemperatureCP
}

type softPickCandidate struct {
	uci   string
	score PackedScore
}

func legalSearchCandidates(pos *chess.Position, search uci.SearchResult) []softPickCandidate {
	codec := chess.UCI()
	out := make([]softPickCandidate, 0, len(search.Lines))
	seen := map[string]struct{}{}
	for _, line := range search.Lines {
		if len(line.PV) == 0 {
			continue
		}
		uciMove := line.PV[0]
		if _, dup := seen[uciMove]; dup {
			continue
		}
		move, err := codec.Decode(pos, uciMove)
		if err != nil || !pos.IsLegal(move) {
			continue
		}
		seen[uciMove] = struct{}{}
		out = append(out, softPickCandidate{
			uci:   uciMove,
			score: PackScore(line.ScoreCP, line.ScoreMate),
		})
	}
	return out
}

func sampleSoftPick(cands []softPickCandidate, temperatureCP int, rng *rand.Rand) (softPickCandidate, error) {
	if len(cands) == 0 {
		return softPickCandidate{}, errors.New("no soft-pick candidates")
	}
	if temperatureCP <= 0 {
		temperatureCP = DefaultSoftPickTemperatureCP
	}
	pool := preferReasonableSoftPick(cands)
	if len(pool) == 1 {
		return pool[0], nil
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}

	best := scoreToCP(pool[0].score)
	cps := make([]int, len(pool))
	for i, cand := range pool {
		cps[i] = scoreToCP(cand.score)
		if cps[i] > best {
			best = cps[i]
		}
	}

	weights := make([]float64, len(pool))
	var sum float64
	temp := float64(temperatureCP)
	for i, cp := range cps {
		w := math.Exp(float64(cp-best) / temp)
		weights[i] = w
		sum += w
	}
	if sum <= 0 {
		return pool[0], nil
	}

	pick := rng.Float64() * sum
	var acc float64
	for i, w := range weights {
		acc += w
		if pick <= acc {
			return pool[i], nil
		}
	}
	return pool[len(pool)-1], nil
}

func preferReasonableSoftPick(cands []softPickCandidate) []softPickCandidate {
	safe := make([]softPickCandidate, 0, len(cands))
	for _, cand := range cands {
		if !matedInOne(cand.score) {
			safe = append(safe, cand)
		}
	}
	if len(safe) == 0 {
		safe = append([]softPickCandidate{}, cands...)
	}

	best := scoreToCP(safe[0].score)
	for _, cand := range safe[1:] {
		if cp := scoreToCP(cand.score); cp > best {
			best = cp
		}
	}
	reasonable := make([]softPickCandidate, 0, len(safe))
	for _, cand := range safe {
		if best-scoreToCP(cand.score) <= reasonableSoftPickWindowCP {
			reasonable = append(reasonable, cand)
		}
	}
	if len(reasonable) == 0 {
		return safe
	}
	return reasonable
}

func matedInOne(score PackedScore) bool {
	return score.Mate != nil && *score.Mate == -1
}

func cloneOpponentConfig(cfg OpponentConfig) OpponentConfig {
	out := cfg
	if cfg.SkillLevel != nil {
		v := *cfg.SkillLevel
		out.SkillLevel = &v
	}
	return out
}
