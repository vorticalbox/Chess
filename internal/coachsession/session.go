package coachsession

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/corentings/chess/v3"
	"go.laravel.com/db"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/movetree"
)

const coachModeMove = "move_coach"

// ChessCoachSession is the mutex-guarded play session aggregate.
type ChessCoachSession struct {
	mu sync.Mutex

	generation int64

	analysis engine.AnalysisEngine
	opponent engine.OpponentEngine
	store    coachstore.CoachStore
	llm      coachllm.CoachLLM
	logger   *slog.Logger

	loaded  *coachstore.LoadedGame
	metrics []coachstore.CoachingMetric

	chessGame *chess.Game
	history   []string

	humanColor chess.Color
	level      string
	model      string

	humanMoveCount int
	runtime        RuntimeInfo

	modelNames []string

	planCache      map[string]cachedPlanCheck
	planCacheOrder []string

	chatCtx chatContext

	allowAnswer bool
	hintCache   map[string]cachedHintEntry

	moveTree        *movetree.MoveTree
	sandboxFinished bool
}

// NewChessCoachSession resumes the latest active game or creates a default
// beginner White game. It hydrates branches/plans/chat, loads move_grade
// metrics, and configures the opponent for the active level.
func NewChessCoachSession(
	analysis engine.AnalysisEngine,
	opponent engine.OpponentEngine,
	store coachstore.CoachStore,
	llm coachllm.CoachLLM,
) (*ChessCoachSession, error) {
	if analysis == nil || opponent == nil || store == nil || llm == nil {
		return nil, fmt.Errorf("coachsession: engines, store, and llm are required")
	}
	s := &ChessCoachSession{
		analysis:   analysis,
		opponent:   opponent,
		store:      store,
		llm:        llm,
		logger:     slog.Default(),
		generation: 1,
		model:      llm.DefaultModel(),
	}
	ctx := context.Background()
	loaded, err := store.LatestActiveGame(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return nil, fmt.Errorf("coachsession: resume: %w", err)
		}
		if err := s.createDefaultGame(ctx); err != nil {
			return nil, err
		}
	} else if err := s.hydrate(ctx, loaded); err != nil {
		return nil, err
	}
	if err := s.configureOpponent(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

// SetRuntimeInfo stores read-only settings fields returned in status/profile.
func (s *ChessCoachSession) SetRuntimeInfo(info RuntimeInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runtime = info
}

// Generation returns the current optimistic-lock generation.
func (s *ChessCoachSession) Generation() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generation
}

// CheckGeneration returns ErrStaleGeneration when gen does not match.
func (s *ChessCoachSession) CheckGeneration(gen int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if gen != s.generation {
		return ErrStaleGeneration
	}
	return nil
}

func (s *ChessCoachSession) bumpGeneration() {
	s.generation++
	s.allowAnswer = false
	s.evictStalePlanCache()
	s.evictHintCache()
}

func (s *ChessCoachSession) createDefaultGame(ctx context.Context) error {
	id, err := newGameID()
	if err != nil {
		return err
	}
	now := coachstore.NowTimestamp()
	game := &coachstore.Game{
		ID:             id,
		CreatedAt:      now,
		UpdatedAt:      now,
		HumanColor:     "white",
		LevelKey:       "beginner",
		Status:         coachstore.GameStatusActive,
		ActiveBranchID: coachstore.MainBranchID,
	}
	target, ok := engine.TargetElo("beginner")
	if ok {
		elo := int64(target)
		game.TargetElo = &elo
	}
	if err := s.store.CreateGame(ctx, game, ""); err != nil {
		return err
	}
	loaded, err := s.store.LoadGame(ctx, id)
	if err != nil {
		return err
	}
	return s.hydrate(ctx, loaded)
}

func (s *ChessCoachSession) hydrate(ctx context.Context, loaded *coachstore.LoadedGame) error {
	if loaded == nil {
		return fmt.Errorf("coachsession: nil loaded game")
	}
	s.loaded = loaded
	s.moveTree = nil
	if err := s.reloadMoveTreeFromLoaded(); err != nil {
		return err
	}
	activeID := loaded.Game.ActiveBranchID
	if activeID == "" {
		activeID = coachstore.MainBranchID
	}
	history, err := s.moveTree.FullHistory(activeID)
	if err != nil {
		return err
	}
	gameStart := s.gameStartFEN()
	game, err := buildChessGame(gameStart, history)
	if err != nil {
		return err
	}
	kind := coachstore.MetricKindMoveGrade
	metrics, err := s.store.ListCoachingMetrics(ctx, loaded.Game.ID, &kind)
	if err != nil {
		return err
	}

	s.metrics = metrics
	s.chessGame = game
	s.history = history
	s.humanColor = parseHumanColor(loaded.Game.HumanColor)
	s.level = loaded.Game.LevelKey
	s.humanMoveCount = countHumanPlies(history, s.humanColor, gameStart)
	s.sandboxFinished = false
	s.refreshSandboxFinishedLocked()
	s.planCache = nil
	s.planCacheOrder = nil
	s.seedChatContextFromLoaded()
	return nil
}

func activeBranch(loaded *coachstore.LoadedGame) coachstore.GameBranch {
	branchID := loaded.Game.ActiveBranchID
	if branchID == "" {
		branchID = coachstore.MainBranchID
	}
	for _, b := range loaded.Branches {
		if b.ID == branchID {
			return b
		}
	}
	for _, b := range loaded.Branches {
		if b.ID == coachstore.MainBranchID {
			return b
		}
	}
	return coachstore.GameBranch{
		ID:          coachstore.MainBranchID,
		StartFEN:    coachstore.StandardStartFEN,
		HistoryJSON: "[]",
	}
}

func (s *ChessCoachSession) currentPosition() *chess.Position {
	if s.chessGame == nil {
		return nil
	}
	return s.chessGame.Position()
}

func (s *ChessCoachSession) plyCount() int {
	return len(s.history)
}

func (s *ChessCoachSession) isActive() bool {
	return s.loaded != nil && s.loaded.Game.Status == coachstore.GameStatusActive
}

func (s *ChessCoachSession) configureOpponent(ctx context.Context) error {
	cfg, err := engine.PresetConfig(s.level)
	if err != nil {
		return err
	}
	return s.opponent.Configure(ctx, cfg)
}

func newGameID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "game-" + hex.EncodeToString(b[:]), nil
}

func parseHistoryJSON(raw string) ([]string, error) {
	if raw == "" || raw == "null" {
		return []string{}, nil
	}
	var moves []string
	if err := json.Unmarshal([]byte(raw), &moves); err != nil {
		return nil, fmt.Errorf("coachsession: history json: %w", err)
	}
	return moves, nil
}

func encodeHistoryJSON(moves []string) string {
	if len(moves) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(moves)
	return string(b)
}

func buildChessGame(startFEN string, history []string) (*chess.Game, error) {
	var opts []chess.GameOption
	if startFEN != "" && startFEN != coachstore.StandardStartFEN {
		opt, err := chess.FEN(startFEN)
		if err != nil {
			return nil, err
		}
		opts = append(opts, opt)
	}
	g := chess.NewGame(opts...)
	codec := chess.UCI()
	for i, uci := range history {
		if _, err := g.MoveText(uci, codec, nil); err != nil {
			return nil, fmt.Errorf("replay ply %d: %w", i+1, err)
		}
	}
	return g, nil
}

func parseHumanColor(color string) chess.Color {
	if color == "black" {
		return chess.Black
	}
	return chess.White
}

func humanColorString(c chess.Color) string {
	if c == chess.Black {
		return "black"
	}
	return "white"
}

func countHumanPlies(history []string, human chess.Color, startFEN string) int {
	pos, err := chess.ParseFEN(startFEN)
	if err != nil {
		pos, _ = chess.ParseFEN(coachstore.StandardStartFEN)
	}
	codec := chess.UCI()
	count := 0
	for _, uci := range history {
		if pos.Turn() == human {
			count++
		}
		move, err := codec.Decode(pos, uci)
		if err != nil {
			break
		}
		pos = pos.Update(move)
	}
	return count
}

func isHumanTurn(pos *chess.Position, human chess.Color) bool {
	return pos != nil && pos.Turn() == human
}

func isEngineTurn(pos *chess.Position, human chess.Color) bool {
	return pos != nil && pos.Turn() != human
}

func coachLLMModelNames(models []coachllm.ModelInfo) []string {
	names := make([]string, 0, len(models))
	for _, m := range models {
		if m.Name != "" {
			names = append(names, m.Name)
		} else if m.ID != "" {
			names = append(names, m.ID)
		}
	}
	return names
}

// refreshModelNames reloads the cached provider model list without holding s.mu.
func (s *ChessCoachSession) refreshModelNames(ctx context.Context) {
	models, _ := s.llm.ListModels(ctx)
	names := coachLLMModelNames(models)
	s.mu.Lock()
	s.modelNames = names
	s.mu.Unlock()
}

func (s *ChessCoachSession) ensureModelNamesUnlocked(ctx context.Context) {
	if len(s.modelNames) > 0 {
		return
	}
	s.mu.Unlock()
	s.refreshModelNames(ctx)
	s.mu.Lock()
}
