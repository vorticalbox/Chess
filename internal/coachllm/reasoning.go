package coachllm

import "strings"

// IsOpenAIReasoningModel reports whether Chat must use OpenAI reasoning
// parameter rules: max_completion_tokens, omitted temperature, and optional
// reasoning_effort. True for model prefixes o1, o3, o4, and gpt-5
// (case-insensitive, including suffixes such as o3-mini) or when
// cfg.ReasoningModel is set by LLM_REASONING_MODEL.
func IsOpenAIReasoningModel(model string, cfg Config) bool {
	if cfg.ReasoningModel {
		return true
	}
	name := strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(name, "o1") ||
		strings.HasPrefix(name, "o3") ||
		strings.HasPrefix(name, "o4") ||
		strings.HasPrefix(name, "gpt-5")
}

// ReasoningEffort returns LLM_REASONING_EFFORT when it is low, medium, or
// high. Unset or unrecognized values yield an empty string so callers omit
// reasoning_effort on the wire.
func ReasoningEffort(cfg Config) string {
	switch effort := strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort)); effort {
	case "low", "medium", "high":
		return effort
	default:
		return ""
	}
}
