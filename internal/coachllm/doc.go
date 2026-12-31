// Package coachllm is the Phase 2 multi-provider LLM adapter.
//
// CoachLLM is the contract later coaching phases use for Chat, ListModels,
// and DefaultModel. Configuration is loaded from Laravel's *config.Env
// (LLM_API, LLM_BASE_URL, LLM_API_KEY, LLM_MODEL, LLM_TIMEOUT, and the
// optional reasoning / thinking variables). Callers never read process
// environment variables directly.
//
// StripThinking removes <think> blocks before verification or display.
// LogFallback emits the design.md structured warning; LogFallbackUsage
// records the same warning plus token counts when they are available.
// WithHTTPClient applies to ListModels only; Chat uses the production
// transport installed by New.
package coachllm
