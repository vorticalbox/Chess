package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// PlanCoachResponse is POST /api/plan/coach success JSON.
type PlanCoachResponse struct {
	PlanID         string                  `json:"plan_id"`
	Level          string                  `json:"level"`
	Content        string                  `json:"content"`
	UIActions      []coachuitools.UIAction `json:"ui_actions"`
	Fallback       bool                    `json:"fallback"`
	FallbackReason string                  `json:"fallback_reason"`
	Attempts       int                     `json:"attempts"`
	AllowAnswer    bool                    `json:"allow_answer"`
}

// PlanCoach generates progressive plan coaching for a cached plan check.
func (s *ChessCoachSession) PlanCoach(ctx context.Context, generation int64, planID, level, model string) (PlanCoachResponse, error) {
	level = strings.TrimSpace(strings.ToLower(level))
	coachLevel := plancoach.Level(level)
	switch coachLevel {
	case plancoach.LevelNudge, plancoach.LevelPointer, plancoach.LevelAnswer:
	default:
		return PlanCoachResponse{}, ErrInvalidPlanCoachLevel
	}

	s.mu.Lock()
	if generation != s.generation {
		s.mu.Unlock()
		return PlanCoachResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		s.mu.Unlock()
		return PlanCoachResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		s.mu.Unlock()
		return PlanCoachResponse{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		s.mu.Unlock()
		return PlanCoachResponse{}, err
	}
	pos := s.currentPosition()
	entry, ok := s.planCache[planID]
	if !ok || entry.Generation != generation {
		s.mu.Unlock()
		return PlanCoachResponse{}, ErrUnknownPlanID
	}
	anchorPly := entry.AnchorPly
	note := entry.Note
	if note == "" {
		note = entry.Result.Note
	}
	gameID := s.loaded.Game.ID
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	startFEN := entry.Result.StartFEN
	analysis := s.analysis
	llm := s.llm
	logger := s.logger
	coachModel := strings.TrimSpace(model)
	if coachModel == "" {
		coachModel = s.model
	}
	allowAnswer := s.allowAnswer
	playerText := planCoachPlayerMentionText(s.chatPlayerMentionTextLocked(), entry.Result)
	s.mu.Unlock()

	facts, err := s.lookupOrBuildPlanCoachFacts(ctx, generation, planID, analysis)
	if err != nil {
		return PlanCoachResponse{}, err
	}
	if note != "" {
		facts.Note = note
	}

	coachRes, err := plancoach.CoachPlan(ctx, llm, facts, coachLevel, plancoach.CoachOpts{
		Model:  coachModel,
		Logger: logger,
		Tools:  coachuitools.ToolDefinitions(),
	})
	if err != nil {
		return PlanCoachResponse{}, err
	}
	effectiveAllow := allowAnswer || coachLevel == plancoach.LevelAnswer
	visualFacts, err := plancoach.PlanFactsForVisualFilter(ctx, analysis, pos.FEN(), effectiveAllow, &facts)
	if err != nil {
		return PlanCoachResponse{}, fmt.Errorf("coachsession: plan coach visual facts: %w", err)
	}
	coachContent, uiActions := finalizePlanCoachContentAndVisuals(
		pos, coachRes.Content, coachRes.ToolCalls, coachLevel, allowAnswer, facts, visualFacts, playerText, logger, coachRes.Fallback,
	)

	uiJSON, err := marshalPlanCoachUI(planID, level, uiActions)
	if err != nil {
		return PlanCoachResponse{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return PlanCoachResponse{}, ErrStaleGeneration
	}
	if !s.isActive() {
		return PlanCoachResponse{}, ErrGameCompleted
	}
	if e, ok := s.planCache[planID]; !ok || e.Generation != generation {
		return PlanCoachResponse{}, ErrUnknownPlanID
	}
	if coachLevel == plancoach.LevelAnswer {
		s.allowAnswer = true
	}
	msg := &coachstore.ChatMessage{
		GameID:         gameID,
		BranchID:       branchID,
		PlyIndex:       anchorPly,
		FEN:            startFEN,
		Role:           "coach",
		Content:        coachContent,
		UIActionsJSON:  uiJSON,
		FallbackReason: coachRes.FallbackReason,
		CreatedAt:      coachstore.NowTimestamp(),
	}
	if coachRes.Fallback {
		msg.Fallback = 1
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return PlanCoachResponse{}, err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)

	return PlanCoachResponse{
		PlanID:         planID,
		Level:          level,
		Content:        coachContent,
		UIActions:      uiActions,
		Fallback:       coachRes.Fallback,
		FallbackReason: coachRes.FallbackReason,
		Attempts:       coachRes.Attempts,
		AllowAnswer:    s.allowAnswer,
	}, nil
}

func (s *ChessCoachSession) lookupOrBuildPlanCoachFacts(
	ctx context.Context,
	generation int64,
	planID string,
	analysis engine.AnalysisEngine,
) (plancoach.PlanCoachFacts, error) {
	s.mu.Lock()
	entry, ok := s.planCache[planID]
	if !ok || entry.Generation != generation {
		s.mu.Unlock()
		return plancoach.PlanCoachFacts{}, ErrUnknownPlanID
	}
	if entry.CoachFacts != nil {
		facts := *entry.CoachFacts
		s.mu.Unlock()
		return facts, nil
	}
	result := entry.Result
	planMoves := planMovesUCI(result)
	s.mu.Unlock()

	facts, err := plancoach.BuildPlanCoachFacts(ctx, analysis, result, planMoves)
	if err != nil {
		return plancoach.PlanCoachFacts{}, fmt.Errorf("coachsession: plan coach facts: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return plancoach.PlanCoachFacts{}, ErrStaleGeneration
	}
	entry, ok = s.planCache[planID]
	if !ok || entry.Generation != generation {
		return plancoach.PlanCoachFacts{}, ErrUnknownPlanID
	}
	if entry.CoachFacts != nil {
		return *entry.CoachFacts, nil
	}
	entry.CoachFacts = &facts
	s.planCache[planID] = entry
	return facts, nil
}

func planMovesUCI(result plancheck.Result) []string {
	out := make([]string, len(result.Plies))
	for i, p := range result.Plies {
		out[i] = p.UCI
	}
	return out
}

func chatBranchID(active string) string {
	if active == "" {
		return coachstore.MainBranchID
	}
	return active
}

// OverridePlanCoachFacts replaces cached coach facts for planID when the plan is still cached.
func (s *ChessCoachSession) OverridePlanCoachFacts(planID string, facts plancoach.PlanCoachFacts) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.planCache[planID]
	if !ok {
		return false
	}
	copyFacts := facts
	entry.CoachFacts = &copyFacts
	s.planCache[planID] = entry
	return true
}

func (s *ChessCoachSession) chatPlayerMentionTextLocked() string {
	var b strings.Builder
	for _, t := range s.chatCtx.Turns {
		if strings.EqualFold(strings.TrimSpace(t.Role), "user") {
			b.WriteString(t.Content)
			b.WriteByte(' ')
		}
	}
	return strings.TrimSpace(b.String())
}