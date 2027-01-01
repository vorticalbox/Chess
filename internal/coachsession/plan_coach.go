package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// PlanCoachResponse is POST /api/plan/coach success JSON.
type PlanCoachResponse struct {
	PlanID         string `json:"plan_id"`
	Level          string `json:"level"`
	Content        string `json:"content"`
	Fallback       bool   `json:"fallback"`
	FallbackReason string `json:"fallback_reason"`
	Attempts       int    `json:"attempts"`
	AllowAnswer    bool   `json:"allow_answer"`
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
	})
	if err != nil {
		return PlanCoachResponse{}, err
	}

	uiJSON, err := marshalPlanCoachUI(planID, level)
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
		Content:        coachRes.Content,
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
		Content:        coachRes.Content,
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