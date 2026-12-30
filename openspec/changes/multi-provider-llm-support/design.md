# Design: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Context

This is Phase 2 of the greenfield Go + Laravel Go chess teaching system. Laravel Go ships a first-party AI SDK (`go.laravel.com/ai`) supporting OpenAI, Anthropic, Ollama, and any OpenAI-compatible endpoint (oMLX, LM Studio, vLLM, OpenRouter), typed function tools, structured output, middleware/hooks, and `go test` fakes. Wrapping `go.laravel.com/ai` behind a focused `CoachLLM` interface keeps all provider configuration, reasoning-model parameter rules, `<think>` cleanup, and fallback logging in one place while keeping every coaching caller easy to test deterministically.

## Goals / Non-Goals

**Goals:**
- Wrap `go.laravel.com/ai` behind a clean Go interface (`CoachLLM`) supporting `ollama`, `openai` (OpenAI API, reasoning models, and OpenAI-compatible servers), and `anthropic` (standard and opt-in extended thinking).
- Read environment configuration cleanly so tests can swap providers/env vars without global-state leaks.
- Keep thinking mode enabled and cleanly strip `<think>...</think>` blocks and Anthropic `thinking` content blocks before verification or UI display.
- Guarantee real-world reasoning-model API compatibility (`max_completion_tokens` / omitted `temperature` on OpenAI `o1`/`o3`/`o4`/`gpt-5`; opt-in `thinking` + non-forced-tool JSON schema on Anthropic) via `go.laravel.com/ai` provider options or HTTP transport middleware if any beta SDK gap is encountered.
- Define a reusable fallback result/logging helper using Go's `log/slog` so all downstream coaching endpoints emit uniform `fallback: bool` and `fallback_reason: string` fields.

**Non-Goals:**
- Token streaming SSE in Phase 2 (coaching responses are short verified turns that must pass deterministic non-leakage verification BEFORE being shown to the player — streaming unverified tokens would violate the zero-leakage rule!).
- Adding non-Laravel third-party AI SDK dependencies.

## Decisions

### 1. Focused `CoachLLM` Go interface over `go.laravel.com/ai`
- **Environment variables**:
  - `LLM_API`: `"ollama"` (default), `"openai"`, or `"anthropic"`
  - `LLM_BASE_URL`: defaults to `http://127.0.0.1:11434` (`ollama`), `https://api.openai.com` (`openai`), or `https://api.anthropic.com` (`anthropic`); normalize trailing slashes and avoid doubling `/v1`
  - `LLM_API_KEY`: optional Bearer token (`openai`) or `x-api-key` (`anthropic`)
  - `LLM_MODEL`: default model name exposed via `DefaultModel()`. If blank, use the first `ListModels()` result; if discovery also fails, leave the default empty so coaching callers fall back with `fallback_reason` `"no LLM model configured"`.
- **`ChatRequest`**:
  - `Model string` (empty means `DefaultModel()`)
  - `System string`
  - `Messages []ChatMessage` (`Role` `user`|`assistant`, `Content`)
  - `MaxTokens int` (caller default `512` unless `LLM_MAX_TOKENS` overrides)
  - `Temperature *float64`, `Seed *int`
  - `JSONSchema json.RawMessage` (optional structured output)
  - `Tools []ToolDef` (empty until Phase 8)
  - `LLM_TIMEOUT`: request timeout in seconds (default `180`)
  - `LLM_MAX_TOKENS`: optional positive int overriding caller `MaxTokens` so thinking/reasoning models are not starved of output budget
  - `LLM_REASONING_MODEL`: optional `"1"`/`"true"` override forcing OpenAI reasoning-model parameter rules (in addition to automatic model-name prefix detection for `o1`, `o3`, `o4`, `gpt-5`)
  - `LLM_REASONING_EFFORT`: optional `"low" | "medium" | "high"` forwarded for OpenAI reasoning models
  - `LLM_ANTHROPIC_THINKING_BUDGET`: optional positive int enabling Anthropic extended thinking (`thinking: {"type": "enabled", "budget_tokens": N}`)
- **Public Go interface**:
  - `Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)` returning `ChatResponse{Content string, EvalCount int, PromptEvalCount int, DoneReason string, ToolCalls []ToolCall}`.
  - `ListModels(ctx context.Context) ([]ModelInfo, error)` returning `[]ModelInfo{{Name, ID}}` (falling back to `[LLM_MODEL]` if model discovery fails on a custom proxy while `LLM_MODEL` is configured).
  - `StripThinking(text string) string` removing `<think>...</think>` blocks and any unclosed leading `<think>...` block.
  - `LogFallback(logger *slog.Logger, mode, model, reason string)` emitting a structured warning log entry.

### 2. Provider configuration & reasoning-model compatibility
- Configure `go.laravel.com/ai` provider clients with `LLM_BASE_URL`, `LLM_API_KEY`, and `LLM_TIMEOUT` (enforcing `context.WithTimeout` per call and bypassing proxy on loopback `127.0.0.1`/`localhost`).
- **Why non-streaming**: Every coaching/hint/chat turn MUST pass deterministic verification (`verify_plan_output` / `verify_socratic_hint` / `coach_tools` filter) before reaching the user; buffering the full completion guarantees zero premature move leaks.
- **OpenAI / OpenAI-compatible**:
  - Standard models use `max_tokens`, optional `temperature`, optional `seed`, and `json_schema` structured output.
  - Reasoning models (`IsOpenAIReasoningModel(model)` — prefix `o1`, `o3`, `o4`, `gpt-5` or `LLM_REASONING_MODEL=1`): ensure `max_completion_tokens` is sent instead of `max_tokens`, omit `temperature`, and forward `reasoning_effort` when `LLM_REASONING_EFFORT` is set (enforced via `go.laravel.com/ai` options or an `http.RoundTripper` normalizer tested against `httptest.NewServer`).
- **Anthropic**:
  - Standard mode forwards `temperature` if set and supports structured JSON schema cleanly via `go.laravel.com/ai`.
  - Extended thinking mode (`LLM_ANTHROPIC_THINKING_BUDGET > 0`): enable `thinking: {"type": "enabled", "budget_tokens": N}`, omit `temperature`, ensure `max_tokens >= N + callerBudget`, and use `output_config.format` JSON schema (never forced `tool_choice`) while excluding returned `thinking` blocks from `Content`.
  - When Phase 8 tools are present under extended thinking, send the tool definitions with automatic/`auto` tool choice only. Never send forced `tool_choice`. If a JSON schema is also requested, prefer tools and parse any JSON object found in the stripped `Content`.
  - Normalize `stop_reason == "max_tokens"` to `DoneReason == "length"`.
- **Ollama**:
  - Native Ollama endpoint via `go.laravel.com/ai` (never sending `think: false`), stripping `<think>...</think>` from `Content`.

### 3. Standardized fallback visibility & diagnostics
- Phase 2 defines the fallback payload (`fallback`, `fallback_reason`) and `LogFallback()` logging. React fallback badges are implemented starting in Phase 4, when the Play UI exists. Every coaching function in Phases 4–11 checks `DoneReason == "length"` and empty stripped `Content`, logs a structured warning via `LogFallback`, and returns `Fallback: true` + `FallbackReason: reason`.

## Risks / Trade-offs

- **[Beta `go.laravel.com/ai` API differences on reasoning/thinking params]** → Inspect the bundled version-matched Laravel Go AI docs inside the module during Phase 2; where `go.laravel.com/ai` already handles reasoning/thinking natively, use its first-class API, and where a specific quirk isn't exposed yet (e.g. `max_completion_tokens` or `output_config.format`), apply a clean, tested `http.RoundTripper` hook so the spec contract is 100% guaranteed against `httptest.NewServer`.
- **[Extended thinking consuming the entire `max_tokens` budget]** → Bumping `max_tokens` above `LLM_ANTHROPIC_THINKING_BUDGET`, honoring `LLM_MAX_TOKENS`, and logging `DoneReason == "length"` / empty stripped replies prevents silent truncation.
