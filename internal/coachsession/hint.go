package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/socratichint"
)

const socraticHintAnalysisNodes = 35000

type cachedHintEntry struct {
	Generation int64
	Data       socratichint.HintData
}

// HintResponse is POST /api/hint success JSON.
type HintResponse struct {
	Level          int    `json:"level"`
	RevealAnswer   bool   `json:"reveal_answer"`
	Content        string `json:"content"`
	UIActions      []coachuitools.UIAction `json:"ui_actions"`
	Fallback       bool   `json:"fallback"`
	FallbackReason string `json:"fallback_reason"`
	Attempts       int    `json:"attempts"`
	AllowAnswer    bool   `json:"allow_answer"`
	MaxLevel       int    `json:"max_level,omitempty"`
	BestSAN        string `json:"best_san,omitempty"`
	BestUCI        string `json:"best_uci,omitempty"`
}

// SocraticHint serves progressive hints or an explicit best-move reveal on the live position.
func (s *ChessCoachSession) SocraticHint(ctx context.Context, generation int64, level int, revealAnswer bool, model string) (HintResponse, error) {
	if revealAnswer {
		return s.socraticHintReveal(ctx, generation, model)
	}
	if level < int(socratichint.Level1) || level > int(socratichint.MaxLevel) {
		return HintResponse{}, ErrInvalidHintLevel
	}
	return s.socraticHintLevel(ctx, generation, socratichint.Level(level), model)
}

func (s *ChessCoachSession) socraticHintLevel(ctx context.Context, generation int64, level socratichint.Level, model string) (HintResponse, error) {
	s.mu.Lock()
	if generation != s.generation {
		s.mu.Unlock()
		return HintResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		s.mu.Unlock()
		return HintResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		s.mu.Unlock()
		return HintResponse{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		s.mu.Unlock()
		return HintResponse{}, err
	}
	pos := s.currentPosition()
	if pos == nil {
		s.mu.Unlock()
		return HintResponse{}, fmt.Errorf("coachsession: no position")
	}
	liveFEN := pos.FEN()
	history := cloneSlice(s.history)
	startFEN, branchID, gameID, plyIndex := hintSessionContext(s)
	analysis := s.analysis
	llm := s.llm
	logger := s.logger
	coachModel := strings.TrimSpace(model)
	if coachModel == "" {
		coachModel = s.model
	}
	gen := s.generation
	playerText := s.chatPlayerMentionTextLocked()
	s.mu.Unlock()

	data, err := s.lookupOrComputeHintData(ctx, gen, startFEN, pos, history, analysis)
	if err != nil {
		return HintResponse{}, err
	}

	activeFacts, err := s.lookupActivePlanAtPly(ctx, generation, int64(plyIndex))
	if err != nil {
		return HintResponse{}, err
	}

	hintRes, err := socratichint.GenerateSocraticHint(ctx, analysis, llm, pos, history, socratichint.HintOpts{
		Level:    level,
		Model:    coachModel,
		Logger:   logger,
		StartFEN: startFEN,
		Tools:    coachuitools.ToolDefinitions(),
	})
	if err != nil {
		return HintResponse{}, err
	}
	hintContent, uiActions := finalizeHintContentAndVisuals(
		pos, hintRes.Content, hintRes.ToolCalls, activeFacts, data, playerText, logger, hintRes.Fallback,
	)

	uiJSON, err := marshalSocraticHintUI(int(level), false, uiActions)
	if err != nil {
		return HintResponse{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return HintResponse{}, ErrStaleGeneration
	}
	if !s.isActive() {
		return HintResponse{}, ErrGameCompleted
	}
	cur := s.currentPosition()
	if cur == nil || cur.FEN() != liveFEN || len(s.history) != len(history) {
		return HintResponse{}, ErrStaleGeneration
	}
	msg := &coachstore.ChatMessage{
		GameID:         gameID,
		BranchID:       branchID,
		PlyIndex:       int64(plyIndex),
		FEN:            liveFEN,
		Role:           "coach",
		Content:        hintContent,
		UIActionsJSON:  uiJSON,
		FallbackReason: hintRes.FallbackReason,
		CreatedAt:      coachstore.NowTimestamp(),
	}
	if hintRes.Fallback {
		msg.Fallback = 1
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return HintResponse{}, err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)

	return HintResponse{
		Level:          int(level),
		RevealAnswer:   false,
		Content:        hintContent,
		UIActions:      uiActions,
		Fallback:       hintRes.Fallback,
		FallbackReason: hintRes.FallbackReason,
		Attempts:       hintRes.Attempts,
		AllowAnswer:    s.allowAnswer,
		MaxLevel:       int(socratichint.MaxLevel),
	}, nil
}

func (s *ChessCoachSession) socraticHintReveal(ctx context.Context, generation int64, model string) (HintResponse, error) {
	_ = model
	s.mu.Lock()
	if generation != s.generation {
		s.mu.Unlock()
		return HintResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		s.mu.Unlock()
		return HintResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		s.mu.Unlock()
		return HintResponse{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		s.mu.Unlock()
		return HintResponse{}, err
	}
	pos := s.currentPosition()
	if pos == nil {
		s.mu.Unlock()
		return HintResponse{}, fmt.Errorf("coachsession: no position")
	}
	liveFEN := pos.FEN()
	history := cloneSlice(s.history)
	startFEN, branchID, gameID, plyIndex := hintSessionContext(s)
	analysis := s.analysis
	gen := s.generation
	s.mu.Unlock()

	data, err := s.lookupOrComputeHintData(ctx, gen, startFEN, pos, history, analysis)
	if err != nil {
		return HintResponse{}, err
	}
	reveal := socratichint.RevealHintAnswer(data, pos)

	uiJSON, err := marshalSocraticHintUI(0, true, nil)
	if err != nil {
		return HintResponse{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return HintResponse{}, ErrStaleGeneration
	}
	if !s.isActive() {
		return HintResponse{}, ErrGameCompleted
	}
	cur := s.currentPosition()
	if cur == nil || cur.FEN() != liveFEN || len(s.history) != len(history) {
		return HintResponse{}, ErrStaleGeneration
	}
	s.allowAnswer = true
	msg := &coachstore.ChatMessage{
		GameID:         gameID,
		BranchID:       branchID,
		PlyIndex:       int64(plyIndex),
		FEN:            liveFEN,
		Role:           "coach",
		Content:        reveal.Content,
		UIActionsJSON:  uiJSON,
		FallbackReason: reveal.FallbackReason,
		CreatedAt:      coachstore.NowTimestamp(),
	}
	if reveal.Fallback {
		msg.Fallback = 1
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return HintResponse{}, err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)

	return HintResponse{
		Level:          0,
		RevealAnswer:   true,
		Content:        reveal.Content,
		UIActions:      nil,
		Fallback:       reveal.Fallback,
		FallbackReason: reveal.FallbackReason,
		Attempts:       reveal.Attempts,
		AllowAnswer:    s.allowAnswer,
		BestSAN:        reveal.BestSAN,
		BestUCI:        reveal.BestUCI,
	}, nil
}

func hintSessionContext(s *ChessCoachSession) (startFEN, branchID, gameID string, plyIndex int) {
	startFEN = s.gameStartFEN()
	branchID = chatBranchID(s.loaded.Game.ActiveBranchID)
	gameID = s.loaded.Game.ID
	return startFEN, branchID, gameID, len(s.history)
}

func (s *ChessCoachSession) hintCacheKey(gen int64, fen string) string {
	return fmt.Sprintf("%d:%s", gen, fen)
}

func (s *ChessCoachSession) lookupHintCacheLocked(gen int64, fen string) (socratichint.HintData, bool) {
	key := s.hintCacheKey(gen, fen)
	if s.hintCache == nil {
		return socratichint.HintData{}, false
	}
	e, ok := s.hintCache[key]
	if !ok || e.Generation != gen {
		return socratichint.HintData{}, false
	}
	return e.Data, true
}

func (s *ChessCoachSession) storeHintCacheLocked(gen int64, fen string, data socratichint.HintData) {
	if s.hintCache == nil {
		s.hintCache = make(map[string]cachedHintEntry)
	}
	s.hintCache[s.hintCacheKey(gen, fen)] = cachedHintEntry{Generation: gen, Data: data}
}

func (s *ChessCoachSession) lookupOrComputeHintData(
	ctx context.Context,
	gen int64,
	startFEN string,
	pos *chess.Position,
	history []string,
	analysis engine.AnalysisEngine,
) (socratichint.HintData, error) {
	fen := pos.FEN()
	s.mu.Lock()
	if data, ok := s.lookupHintCacheLocked(gen, fen); ok {
		s.mu.Unlock()
		return data, nil
	}
	s.mu.Unlock()

	data, err := socratichint.ComputeSocraticHintDataWithStart(ctx, analysis, startFEN, pos, history, socraticHintAnalysisNodes)
	if err != nil {
		return socratichint.HintData{}, err
	}

	s.mu.Lock()
	if cached, ok := s.lookupHintCacheLocked(gen, fen); ok {
		s.mu.Unlock()
		return cached, nil
	}
	s.storeHintCacheLocked(gen, fen, data)
	s.mu.Unlock()
	return data, nil
}

func (s *ChessCoachSession) evictHintCache() {
	if len(s.hintCache) == 0 {
		return
	}
	gen := s.generation
	for k, e := range s.hintCache {
		if e.Generation != gen {
			delete(s.hintCache, k)
		}
	}
}