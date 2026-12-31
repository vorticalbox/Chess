package coachllm

import "strings"

// normalizeBaseURL trims surrounding space and trailing slashes from an LLM
// base URL. Callers apply provider-specific /v1 rules after this step.
func normalizeBaseURL(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

// chatCompletionsBaseURL returns the OpenAI / Ollama Chat Completions base.
// The result always ends in /v1 and never doubles that suffix, so the SDK
// posts to /v1/chat/completions whether LLM_BASE_URL included /v1 or not.
func chatCompletionsBaseURL(raw string) string {
	base := normalizeBaseURL(raw)
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, "/v1") {
		return base
	}
	return base + "/v1"
}

// anthropicOriginURL returns the trimmed Anthropic origin. Laravel Go's
// Anthropic driver posts /v1/messages whether this origin already ends in
// /v1 or not, so Chat may pass either shape through unchanged.
func anthropicOriginURL(raw string) string {
	return normalizeBaseURL(raw)
}

// listModelsURL returns the GET /v1/models URL for OpenAI, Ollama, and
// Anthropic. A trailing /v1 on the origin is stripped first so the path is
// never /v1/v1/models.
func listModelsURL(raw string) string {
	origin := stripV1Suffix(normalizeBaseURL(raw))
	if origin == "" {
		return ""
	}
	return origin + "/v1/models"
}

func stripV1Suffix(base string) string {
	return strings.TrimSuffix(base, "/v1")
}
