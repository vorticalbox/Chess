package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

const maxPlanChatMessageLen = 4000

// PlanChatResponse is POST /api/plan/chat success JSON.
type PlanChatResponse struct {
	Content        string                    `json:"content"`
	UIActions      []coachuitools.UIAction   `json:"ui_actions"`
	Fallback       bool                      `json:"fallback"`
	FallbackReason string                    `json:"fallback_reason"`
	Attempts       int                       `json:"attempts"`
	AllowAnswer    bool                      `json:"allow_answer"`
}

// PlanChat handles one conversational plan-coaching turn on the live position.
func (s *ChessCoachSession) PlanChat(
	ctx context.Context,
	generation int64,
	fen, message, model string,
	revealAnswer bool,
) (PlanChatResponse, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return PlanChatResponse{}, fmt.Errorf("coachsession: message is required")
	}
	if len(message) > maxPlanChatMessageLen {
		return PlanChatResponse{}, fmt.Errorf("coachsession: message exceeds %d characters", maxPlanChatMessageLen)
	}

	s.mu.Lock()
	if generation != s.generation {
		s.mu.Unlock()
		return PlanChatResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		s.mu.Unlock()
		return PlanChatResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		s.mu.Unlock()
		return PlanChatResponse{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		s.mu.Unlock()
		return PlanChatResponse{}, err
	}
	pos := s.currentPosition()
	if pos == nil {
		s.mu.Unlock()
		return PlanChatResponse{}, fmt.Errorf("coachsession: no position")
	}
	liveFEN := pos.FEN()
	if strings.TrimSpace(fen) != liveFEN {
		s.mu.Unlock()
		return PlanChatResponse{}, ErrMismatchedFEN
	}

	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	gameID := s.loaded.Game.ID
	plyIndex := int64(len(s.history))
	allowAnswer := s.allowAnswer
	humanColor := humanColorString(s.humanColor)
	analysis := s.analysis
	llm := s.llm
	logger := s.logger
	coachModel := strings.TrimSpace(model)
	if coachModel == "" {
		coachModel = s.model
	}

	if s.chatCtx.Generation != s.generation || s.chatCtx.FEN != liveFEN || s.chatCtx.BranchID != branchID {
		s.syncChatContextMetadata()
		s.seedChatContextFromLoaded()
	} else if len(s.chatCtx.Turns) == 0 {
		s.seedChatContextFromLoaded()
	}

	userUI := "[]"
	userMsg := &coachstore.ChatMessage{
		GameID:        gameID,
		BranchID:      branchID,
		PlyIndex:      plyIndex,
		FEN:           liveFEN,
		Role:          "user",
		Content:       message,
		UIActionsJSON: userUI,
		CreatedAt:     coachstore.NowTimestamp(),
	}
	if err := s.store.AppendChatMessage(ctx, userMsg); err != nil {
		s.mu.Unlock()
		return PlanChatResponse{}, err
	}
	userMsgID := userMsg.ID
	s.loaded.Chat = append(s.loaded.Chat, *userMsg)
	s.appendChatContextTurnUnlocked("user", message)

	extract := planchat.ExtractChatMoves(pos, message)
	chatTurns := s.chatContextTurnsCopy()
	branch := activeBranch(s.loaded)
	startFEN := branch.StartFEN
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	history := cloneSlice(s.history)

	activeFacts, err := s.lookupActivePlanAtPly(ctx, generation, plyIndex)
	if err != nil {
		rbErr := s.rollbackLastPlanChatUserTurnLocked(ctx, userMsgID)
		s.mu.Unlock()
		if rbErr != nil {
			return PlanChatResponse{}, rbErr
		}
		return PlanChatResponse{}, err
	}
	s.mu.Unlock()

	var chatLineFacts *plancoach.PlanCoachFacts
	if extract.Kind == planchat.ExtractLine {
		facts, err := evaluateChatLinePlan(ctx, analysis, startFEN, history, liveFEN, extract.UCIMoves)
		if err != nil {
			return s.abortPlanChatAfterUserPersist(ctx, userMsgID, err)
		}
		chatLineFacts = facts
	}

	chatInput := planchat.ChatInput{
		FEN:             liveFEN,
		HumanColor:      humanColor,
		AllowAnswer:     allowAnswer,
		RevealAnswer:    revealAnswer,
		ActivePlanFacts: activeFacts,
		ChatLineFacts:   chatLineFacts,
		ChatTurns:       chatTurns,
		Extract:         extract,
	}

	chatRes, err := planchat.ChatAboutPlan(ctx, llm, chatInput, planchat.ChatOpts{
		Model:  coachModel,
		Logger: logger,
		Tools:  coachuitools.ToolDefinitions(),
	})
	if err != nil {
		return s.abortPlanChatAfterUserPersist(ctx, userMsgID, err)
	}
	visualFacts, err := planchat.VerifierFactsForVisuals(ctx, analysis, chatInput, chatRes.AllowAnswer)
	if err != nil {
		return s.abortPlanChatAfterUserPersist(ctx, userMsgID, fmt.Errorf("coachsession: plan chat visual facts: %w", err))
	}
	chatContent, uiActions := finalizePlanChatContentAndVisuals(pos, chatRes.Content, chatRes.ToolCalls, chatInput, chatRes.AllowAnswer, visualFacts, logger)
	chatRes.Content = chatContent

	uiJSON, err := marshalPlanChatUI(uiActions)
	if err != nil {
		return s.abortPlanChatAfterUserPersist(ctx, userMsgID, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return s.rejectPlanChatAfterUserPersistLocked(ctx, userMsgID, ErrStaleGeneration)
	}
	if !s.isActive() {
		return s.rejectPlanChatAfterUserPersistLocked(ctx, userMsgID, ErrGameCompleted)
	}
	cur := s.currentPosition()
	if cur == nil || cur.FEN() != liveFEN {
		return s.rejectPlanChatAfterUserPersistLocked(ctx, userMsgID, ErrStaleGeneration)
	}
	if chatRes.AllowAnswer || revealAnswer {
		s.allowAnswer = true
	}

	coachMsg := &coachstore.ChatMessage{
		GameID:         gameID,
		BranchID:       branchID,
		PlyIndex:       plyIndex,
		FEN:            liveFEN,
		Role:           "coach",
		Content:        chatRes.Content,
		UIActionsJSON:  uiJSON,
		FallbackReason: chatRes.FallbackReason,
		CreatedAt:      coachstore.NowTimestamp(),
	}
	if chatRes.Fallback {
		coachMsg.Fallback = 1
	}
	if err := s.store.AppendChatMessage(ctx, coachMsg); err != nil {
		return s.rejectPlanChatAfterUserPersistLocked(ctx, userMsgID, err)
	}
	s.loaded.Chat = append(s.loaded.Chat, *coachMsg)
	s.appendChatContextTurnUnlocked("coach", chatRes.Content)

	return PlanChatResponse{
		Content:        chatRes.Content,
		UIActions:      uiActions,
		Fallback:       chatRes.Fallback,
		FallbackReason: chatRes.FallbackReason,
		Attempts:       chatRes.Attempts,
		AllowAnswer:    s.allowAnswer,
	}, nil
}

func (s *ChessCoachSession) abortPlanChatAfterUserPersist(ctx context.Context, userMsgID int64, cause error) (PlanChatResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rejectPlanChatAfterUserPersistLocked(ctx, userMsgID, cause)
}

func (s *ChessCoachSession) rejectPlanChatAfterUserPersistLocked(
	ctx context.Context,
	userMsgID int64,
	cause error,
) (PlanChatResponse, error) {
	if err := s.rollbackLastPlanChatUserTurnLocked(ctx, userMsgID); err != nil {
		return PlanChatResponse{}, err
	}
	return PlanChatResponse{}, cause
}

func evaluateChatLinePlan(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	startFEN string,
	history []string,
	liveFEN string,
	uciMoves []string,
) (*plancoach.PlanCoachFacts, error) {
	g, err := buildChessGame(startFEN, history)
	if err != nil {
		return nil, err
	}
	if g.Position().FEN() != liveFEN {
		return nil, fmt.Errorf("coachsession: chat line fen mismatch")
	}
	result, err := plancheck.CheckPlan(ctx, analysis, g, cloneSlice(uciMoves), "", engine.DefaultAnalysisNodes)
	if err != nil {
		return nil, fmt.Errorf("coachsession: chat line check: %w", err)
	}
	facts, err := plancoach.BuildPlanCoachFacts(ctx, analysis, result, cloneSlice(uciMoves))
	if err != nil {
		return nil, err
	}
	return &facts, nil
}