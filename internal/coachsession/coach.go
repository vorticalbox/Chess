package coachsession

import (
	"context"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
)

// MoveCoach generates grounded commentary for a completed human ply.
func (s *ChessCoachSession) MoveCoach(ctx context.Context, generation int64, ply int64) (CoachCard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return CoachCard{}, ErrStaleGeneration
	}
	if ply <= 0 || int(ply) > len(s.history) {
		return CoachCard{}, fmt.Errorf("coachsession: invalid ply %d", ply)
	}
	detail, grade, ok := metricDetailAtPly(s.metrics, ply)
	if !ok {
		return CoachCard{}, fmt.Errorf("coachsession: no grade for ply %d", ply)
	}
	uci, _ := playedMoveFromHistory(s.history, ply)
	branch := activeBranch(s.loaded)
	startFEN := branch.StartFEN
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	before, after, err := positionBeforeAfter(startFEN, s.history, ply)
	if err != nil {
		return CoachCard{}, err
	}
	bestSAN := ""
	if gradeAllowsBestMove(grade.Code) {
		bestSAN = bestSANForCoach(ctx, s.analysis, before)
	}
	facts := MoveCoachFacts{
		FENBefore:    before.FEN(),
		FENAfter:     after.FEN(),
		PlayedSAN:    detail.PlayedSAN,
		PlayedUCI:    detail.PlayedUCI,
		GradeCode:    grade.Code,
		LossCP:       grade.LossCP,
		BestSAN:      bestSAN,
		EvalBeforeCP: detail.EvalBeforeCP,
		WasCapture:   moveWasCapture(before, uci),
		WasCheck:     after.IsCheck(),
	}

	content, fallback, reason := s.generateCoachText(ctx, facts)
	fenAfter := after.FEN()
	msg := &coachstore.ChatMessage{
		GameID:         s.loaded.Game.ID,
		BranchID:       s.loaded.Game.ActiveBranchID,
		PlyIndex:       ply,
		FEN:            fenAfter,
		Role:           "coach",
		Content:        content,
		UIActionsJSON:  "[]",
		FallbackReason: reason,
		CreatedAt:      coachstore.NowTimestamp(),
	}
	if fallback {
		msg.Fallback = 1
	}
	if err := s.store.AppendChatMessage(ctx, msg); err != nil {
		return CoachCard{}, err
	}
	s.loaded.Chat = append(s.loaded.Chat, *msg)

	card := CoachCard{
		PlyIndex:       ply,
		GradeCode:      grade.Code,
		LossCP:         ptrInt64(int64(grade.LossCP)),
		PlayedSAN:      detail.PlayedSAN,
		PlayedUCI:      detail.PlayedUCI,
		Content:        content,
		Fallback:       fallback,
		FallbackReason: reason,
	}
	return card, nil
}

func (s *ChessCoachSession) generateCoachText(ctx context.Context, facts MoveCoachFacts) (content string, fallback bool, reason string) {
	model := s.model
	if model == "" {
		model = s.llm.DefaultModel()
	}
	prompt := buildMoveCoachPrompt(facts)
	try := func() (string, error) {
		resp, err := s.llm.Chat(ctx, coachllm.ChatRequest{
			Model:    model,
			System:   moveCoachSystem,
			Messages: []coachllm.ChatMessage{{Role: "user", Content: prompt}},
		})
		if err != nil {
			return "", err
		}
		stripped := coachllm.StripThinking(resp.Content)
		if stripped == "" {
			coachllm.LogFallbackUsage(s.logger, coachModeMove, model, "empty_after_strip", resp.EvalCount, resp.PromptEvalCount)
			return "", fmt.Errorf("empty after strip")
		}
		if err := VerifyMoveCoach(facts, stripped); err != nil {
			return "", err
		}
		return stripped, nil
	}
	if text, err := try(); err == nil {
		return text, false, ""
	}
	if text, err := try(); err == nil {
		return text, false, ""
	}
	tpl := renderMoveCoachTemplate(facts)
	coachllm.LogFallback(s.logger, coachModeMove, model, "verification_or_llm_failure")
	return tpl, true, "verification_or_llm_failure"
}

const moveCoachSystem = "You are a chess coach. Use only the verified facts provided. Write 1-2 short sentences."

func buildMoveCoachPrompt(facts MoveCoachFacts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Played move: %s (%s)\n", facts.PlayedSAN, facts.PlayedUCI)
	fmt.Fprintf(&b, "Grade: %s (loss %d cp)\n", facts.GradeCode, facts.LossCP)
	if facts.BestSAN != "" {
		fmt.Fprintf(&b, "Best line started with: %s\n", facts.BestSAN)
	}
	if facts.WasCapture {
		b.WriteString("The move was a capture.\n")
	}
	if facts.WasCheck {
		b.WriteString("The move gave check.\n")
	}
	b.WriteString("Comment on the move using only these facts.")
	return b.String()
}

func renderMoveCoachTemplate(facts MoveCoachFacts) string {
	switch facts.GradeCode {
	case "best", "excellent":
		return fmt.Sprintf("Solid choice with %s — keep the pressure on.", facts.PlayedSAN)
	case "good":
		return fmt.Sprintf("%s is reasonable here. Look for the most active follow-up.", facts.PlayedSAN)
	case "inaccuracy", "mistake", "blunder":
		if facts.BestSAN != "" {
			return fmt.Sprintf("%s loosened your grip; %s was stronger.", facts.PlayedSAN, facts.BestSAN)
		}
		return fmt.Sprintf("%s cost some evaluation — reconsider the critical square activity.", facts.PlayedSAN)
	default:
		return fmt.Sprintf("You played %s. Review how the position changed.", facts.PlayedSAN)
	}
}

func positionBeforeAfter(startFEN string, history []string, ply int64) (*chess.Position, *chess.Position, error) {
	pos, err := chess.ParseFEN(startFEN)
	if err != nil {
		return nil, nil, err
	}
	codec := chess.UCI()
	idx := int(ply) - 1
	for i := 0; i < idx; i++ {
		move, err := codec.Decode(pos, history[i])
		if err != nil {
			return nil, nil, err
		}
		pos = pos.Update(move)
	}
	move, err := codec.Decode(pos, history[idx])
	if err != nil {
		return nil, nil, err
	}
	before := pos
	after := before.Update(move)
	return before, after, nil
}

func moveWasCapture(before *chess.Position, uci string) bool {
	move, err := chess.UCI().Decode(before, uci)
	if err != nil {
		return false
	}
	return before.Board().Piece(move.To()) != chess.NoPiece
}

func ptrInt64(v int64) *int64 { return &v }