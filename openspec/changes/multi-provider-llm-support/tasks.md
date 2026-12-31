# Tasks: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## 1. Multi-Provider CoachLLM Adapter over Laravel Go AI SDK

- [x] 1.1 Implement the `CoachLLM` adapter over `go.laravel.com/ai` with environment configuration (`LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, `LLM_MAX_TOKENS`, `LLM_REASONING_MODEL`, `LLM_REASONING_EFFORT`, `LLM_ANTHROPIC_THINKING_BUDGET`), `StripThinking()`, `LogFallback()` (`log/slog`), `ListModels()`, and `Chat()` across `ollama`, `openai` (standard + OpenAI-compatible + reasoning-model `max_completion_tokens`/omitted `temperature`/optional `reasoning_effort` + JSON schema), and `anthropic` (standard + opt-in extended thinking with `output_config.format` JSON schema compatibility, `thinking`-block exclusion, and `max_tokens` -> `length` normalization).

## 2. Unit Tests and Diagnostics

- [x] 2.1 Add comprehensive `go test -race` unit tests using `net/http/httptest` servers and `go.laravel.com/ai` fakes covering all three providers (`ollama`, `openai`, `anthropic`): standard chat (asserting thinking is never disabled), OpenAI reasoning-model parameter translation (`o3`/`gpt-5`/`LLM_REASONING_MODEL=1`), Anthropic extended thinking + JSON schema compatibility, `<think>` stripping (closed and unclosed) and Anthropic `thinking` content-block filtering, `LLM_MAX_TOKENS` override, `ListModels()`, auth headers, HTTP 4xx/5xx error propagation, context timeouts, invalid `LLM_API`, and structured `LogFallback()` output.

## 3. Documentation and Verification

- [x] 3.1 Document all `LLM_*` environment variables in project documentation with ready-to-run examples for Ollama, OpenAI (including reasoning models), oMLX / OpenAI-compatible servers, and Anthropic (standard and extended thinking).
- [x] 3.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm all Phase 0–2 checks pass before stopping for user review.
