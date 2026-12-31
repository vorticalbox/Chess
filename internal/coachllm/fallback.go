package coachllm

import "log/slog"

// LogFallback emits the design.md structured warning for a coaching fallback.
// Phase 4 callers pass the coaching mode, model identifier, and exact reason.
func LogFallback(logger *slog.Logger, mode, model, reason string) {
	fallbackLogger(logger).Warn("llm fallback",
		slog.String("mode", mode),
		slog.String("model", model),
		slog.String("reason", reason),
	)
}

// LogFallbackUsage emits the same structured warning as LogFallback and also
// records eval_count and prompt_eval_count when those ChatResponse fields are
// available. Truncation and empty-stripped-reply paths should call this helper
// so logs include token counts.
func LogFallbackUsage(logger *slog.Logger, mode, model, reason string, evalCount, promptEvalCount int) {
	fallbackLogger(logger).Warn("llm fallback",
		slog.String("mode", mode),
		slog.String("model", model),
		slog.String("reason", reason),
		slog.Int("eval_count", evalCount),
		slog.Int("prompt_eval_count", promptEvalCount),
	)
}

func fallbackLogger(logger *slog.Logger) *slog.Logger {
	if logger == nil {
		return slog.Default()
	}
	return logger
}
