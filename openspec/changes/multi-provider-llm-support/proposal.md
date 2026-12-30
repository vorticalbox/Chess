# Proposal: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Why

Because this greenfield chess teacher prioritizes high-quality coaching and teaching over sub-second local latency, users should be able to point it at local Ollama, OpenAI (including reasoning models such as `o1`/`o3`/`gpt-5` and OpenAI-compatible servers like oMLX, LM Studio, and vLLM), or Anthropic Claude (including optional extended thinking). Building a clean `CoachLLM` wrapper around Laravel Go's built-in AI SDK (`go.laravel.com/ai`) — enriched with `<think>` stripping, reasoning-model parameter compatibility, token-limit diagnostics, test fakes, and an explicit fallback-visibility contract — guarantees that every coaching surface (Play move commentary, Plan Coaching, Socratic Hints, Plan Chat, and Lessons) degrades transparently whenever a provider is offline or fails verification.

## What Changes

- Implement a `CoachLLM` adapter layer over Laravel Go's `go.laravel.com/ai` reading `LLM_API` (`ollama` default, `openai`, or `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, optional `LLM_MAX_TOKENS`, optional `LLM_REASONING_MODEL` / `LLM_REASONING_EFFORT` (for OpenAI reasoning models), and optional `LLM_ANTHROPIC_THINKING_BUDGET` (for Anthropic extended thinking).
- Support `Chat(ctx, req)` and `ListModels(ctx)` uniformly across `ollama`, `openai` (including OpenAI-compatible servers), and `anthropic`, normalizing responses to `{Content, EvalCount, PromptEvalCount, DoneReason, ToolCalls}`.
- Provide first-class compatibility with thinking/reasoning models (using `go.laravel.com/ai` provider options or clean request middleware/hooks wherever needed):
  - Keep thinking enabled by default (never send a thinking-disable flag); strip `<think>...</think>` text blocks (including unclosed leading `<think>`) and ignore Anthropic `thinking` content blocks before verification or UI display.
  - For OpenAI reasoning models (`o1*`, `o3*`, `o4*`, `gpt-5*`, or `LLM_REASONING_MODEL=1`), ensure `max_completion_tokens` is sent instead of `max_tokens`, omit `temperature`, and forward optional `reasoning_effort` when `LLM_REASONING_EFFORT` is set.
  - For Anthropic extended thinking (`LLM_ANTHROPIC_THINKING_BUDGET > 0`), enable `thinking: {"type": "enabled", "budget_tokens": N}`, omit `temperature`, ensure `max_tokens > budget_tokens`, and use Anthropic structured JSON output (`output_config.format`) instead of forced `tool_choice` (which Anthropic rejects under extended thinking).
- Emit clear structured server warning logs (`log/slog`) on empty stripped replies, token-limit truncations (`DoneReason == "length"`), HTTP/timeout errors, and verification rejections, and define the standard fallback payload contract (`fallback: bool`, `fallback_reason: string`) used across all coaching endpoints and React UI cards.
- Add `httptest.NewServer` + `go.laravel.com/ai` fake unit tests covering all three providers, reasoning-model parameters, extended thinking + JSON schema compatibility, thinking-block stripping, timeouts, and error handling, plus provider setup documentation.

## Capabilities

### New Capabilities

- `llm-provider-adapter`: Environment-configured Ollama, OpenAI (standard, OpenAI-compatible, and reasoning models), and Anthropic (standard and opt-in extended thinking) `CoachLLM` layer over `go.laravel.com/ai`, with response normalization, thinking-block cleanup, and token-limit diagnostics.
- `fallback-visibility`: Standardized `fallback` / `fallback_reason` payload contract and structured server-side warning logging whenever an LLM call fails or fails deterministic output verification.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `CoachLLM` wrapper package over `go.laravel.com/ai`.
- **Downstream specs**: `core-play-app`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, and `chess-fundamentals-onboarding` all call `CoachLLM` and follow its `fallback` / `fallback_reason` contract.
- **Tests**: `go test -race` unit tests using `net/http/httptest` servers and `go.laravel.com/ai` test fakes covering `ollama`, `openai`, and `anthropic`.
- **Docs**: Environment-variable and provider-configuration reference (Ollama, OpenAI / reasoning models / oMLX, Anthropic / extended thinking).
- **Out of Scope**: Model fine-tuning and external third-party AI SDKs outside `go.laravel.com/ai`.
