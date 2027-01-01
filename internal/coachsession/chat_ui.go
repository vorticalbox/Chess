package coachsession

import (
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
	"github.com/vorticalbox/chess/internal/socratichint"
)

const displayedOnBoardProse = "Displayed on board"

func marshalPlanCoachUI(planID, level string, visualActions []coachuitools.UIAction) (string, error) {
	payload := map[string]any{
		"kind":    "plan_coach",
		"level":   level,
		"plan_id": planID,
	}
	if len(visualActions) > 0 {
		payload["visual_actions"] = visualActions
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func marshalPlanChatUI(visualActions []coachuitools.UIAction) (string, error) {
	payload := map[string]any{"kind": "plan_chat"}
	if len(visualActions) > 0 {
		payload["visual_actions"] = visualActions
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func marshalSocraticHintUI(level int, reveal bool, visualActions []coachuitools.UIAction) (string, error) {
	payload := map[string]any{
		"kind":   "socratic_hint",
		"level":  level,
		"reveal": reveal,
	}
	if len(visualActions) > 0 {
		payload["visual_actions"] = visualActions
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// planCoachPlayerMentionText builds open_fork mention grounding for plan coaching:
// saved plan SAN/UCI moves (board-submitted) plus optional chat user turns.
func planCoachPlayerMentionText(chatText string, result plancheck.Result) string {
	var parts []string
	if plan := savedPlanMovesMentionText(result); plan != "" {
		parts = append(parts, plan)
	}
	if chat := strings.TrimSpace(chatText); chat != "" {
		parts = append(parts, chat)
	}
	return strings.Join(parts, " ")
}

func savedPlanMovesMentionText(result plancheck.Result) string {
	var b strings.Builder
	for _, p := range result.Plies {
		if san := strings.TrimSpace(p.SAN); san != "" {
			b.WriteString(san)
			b.WriteByte(' ')
		}
		if uci := strings.TrimSpace(p.UCI); uci != "" {
			b.WriteString(uci)
			b.WriteByte(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func finalizePlanChatContentAndVisuals(
	pos *chess.Position,
	content string,
	toolCalls []coachllm.ToolCall,
	input planchat.ChatInput,
	allowAnswer bool,
	visualFacts *plancoach.PlanCoachFacts,
	logger *slog.Logger,
) (string, []coachuitools.UIAction) {
	visuals := resolveValidatedVisuals(pos, toolCalls, coachuitools.ModePlanChat, allowAnswer, visualFacts, nil, planchat.PlayerMentionText(input.ChatTurns), logger)
	if strings.TrimSpace(content) == "" && len(visuals) > 0 {
		content = displayedOnBoardProse
	} else if len(visuals) == 0 {
		visuals = deterministicPlanVisuals(visualFacts)
	}
	return content, visuals
}

func finalizePlanCoachContentAndVisuals(
	pos *chess.Position,
	content string,
	toolCalls []coachllm.ToolCall,
	level plancoach.Level,
	allowAnswer bool,
	facts plancoach.PlanCoachFacts,
	visualFacts *plancoach.PlanCoachFacts,
	playerText string,
	logger *slog.Logger,
	fallback bool,
) (string, []coachuitools.UIAction) {
	mode := coachuitools.ModePlanNudge
	switch level {
	case plancoach.LevelPointer:
		mode = coachuitools.ModePlanPointer
	case plancoach.LevelAnswer:
		mode = coachuitools.ModePlanAnswer
		allowAnswer = true
	}
	effectiveAllow := allowAnswer || level == plancoach.LevelAnswer
	filterFacts := visualFacts
	if filterFacts == nil {
		filterFacts = &facts
	}
	visuals := resolveValidatedVisuals(pos, toolCalls, mode, effectiveAllow, filterFacts, nil, playerText, logger)
	if strings.TrimSpace(content) == "" && len(visuals) > 0 {
		content = displayedOnBoardProse
	} else if len(visuals) == 0 {
		visuals = deterministicPlanVisuals(&facts)
	}
	_ = fallback
	return content, visuals
}

func finalizeHintContentAndVisuals(
	pos *chess.Position,
	content string,
	toolCalls []coachllm.ToolCall,
	facts *plancoach.PlanCoachFacts,
	data socratichint.HintData,
	playerText string,
	logger *slog.Logger,
	fallback bool,
) (string, []coachuitools.UIAction) {
	visuals := resolveValidatedVisuals(pos, toolCalls, coachuitools.ModeHint, false, facts, &data, playerText, logger)
	if strings.TrimSpace(content) == "" && len(visuals) > 0 {
		content = displayedOnBoardProse
	} else if len(visuals) == 0 {
		visuals = deterministicHintVisuals(facts, data)
	}
	_ = fallback
	return content, visuals
}

func resolveValidatedVisuals(
	pos *chess.Position,
	calls []coachllm.ToolCall,
	mode coachuitools.Mode,
	allowAnswer bool,
	planFacts *plancoach.PlanCoachFacts,
	hintData *socratichint.HintData,
	playerText string,
	logger *slog.Logger,
) []coachuitools.UIAction {
	if pos == nil {
		return nil
	}
	validated := coachuitools.ValidateToolCalls(pos, calls, logger)
	return coachuitools.FilterSocratic(pos, validated, coachuitools.FilterContext{
		Mode:        mode,
		AllowAnswer: allowAnswer,
		PlanFacts:   planFacts,
		HintData:    hintData,
		PlayerText:  playerText,
		Logger:      logger,
	})
}

func deterministicPlanVisuals(facts *plancoach.PlanCoachFacts) []coachuitools.UIAction {
	if facts == nil {
		return nil
	}
	return coachuitools.FallbackFromPlanCheck(*facts)
}

func deterministicHintVisuals(facts *plancoach.PlanCoachFacts, data socratichint.HintData) []coachuitools.UIAction {
	if facts == nil {
		return nil
	}
	return coachuitools.FallbackFromPlanCheckForHint(*facts, data)
}

func coachUIActionKind(uiJSON string) string {
	trimmed := strings.TrimSpace(uiJSON)
	if trimmed == "" || trimmed == "[]" {
		return ""
	}
	if strings.HasPrefix(trimmed, "[") {
		return "legacy_visual"
	}
	var obj struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal([]byte(uiJSON), &obj); err != nil {
		return ""
	}
	switch obj.Kind {
	case "coach_visual":
		return "coach_visual"
	default:
		return obj.Kind
	}
}