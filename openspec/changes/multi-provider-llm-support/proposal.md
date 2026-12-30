# Proposal: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Why

Because this greenfield chess teacher prioritizes high-quality coaching and teaching over sub-second local latency, users should be able to point it at local Ollama, OpenAI (including reasoning models such as `o1`/`o3`/`gpt-5` and OpenAI-compatible servers like oMLX, LM Studio, and vLLM), or Anthropic Claude (including optional extended thinking) using zero third-party SDKs. Designing a clean, unified transport (`src/llm.py`) and explicit fallback-visibility contract up front guarantees that every coaching surface (Play move commentary, Plan Coaching, Socratic Hints, Plan Chat, and Lessons) degrades transparently whenever a provider is offline or fails verification.

## What Changes

- Create `src/llm.py` providing a zero-SDK stdlib (`urllib.request` + `logging`) multi-provider LLM client reading `LLM_API` (`ollama` default, `openai`, or `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, optional `LLM_MAX_TOKENS`, optional `LLM_REASONING_MODEL` / `LLM_REASONING_EFFORT` (for OpenAI reasoning models), and optional `LLM_ANTHROPIC_THINKING_BUDGET` (for Anthropic extended thinking).
- Support `chat(...)` and `list_models()` uniformly across all three providers (`ollama`, `openai`, `anthropic`), normalizing responses to `{"content", "eval_count", "prompt_eval_count", "done_reason", "tool_calls"}`.
- Provide first-class compatibility with thinking/reasoning models:
  - Keep thinking enabled by default (never send a thinking-disable flag); strip `<think>...</think>` text blocks (including unclosed leading `<think>`) and ignore Anthropic `thinking` content blocks before verification or UI display.
  - For OpenAI reasoning models (`o1*`, `o3*`, `o4*`, `gpt-5*`, or `LLM_REASONING_MODEL=1`), send `max_completion_tokens` instead of `max_tokens`, omit `temperature`, and forward optional `reasoning_effort` when `LLM_REASONING_EFFORT` is set.
  - For Anthropic extended thinking (`LLM_ANTHROPIC_THINKING_BUDGET > 0`), send `thinking: {"type": "enabled", "budget_tokens": N}`, omit `temperature`, ensure `max_tokens > budget_tokens`, and use Anthropic structured JSON output (`output_config.format` / schema-enforced JSON response) instead of forced `tool_choice: {"type": "tool"}` (which Anthropic rejects when extended thinking is enabled).
- Emit clear server warning logs on empty stripped replies, token-limit truncations (`done_reason == "length"`), HTTP/timeout errors, and verification rejections, and define the standard fallback payload contract (`fallback: bool`, `fallback_reason: str`) used across all coaching endpoints and UI cards.
- Add fake-HTTP-server unit tests in `src/test_llm_provider.py` covering all three providers, reasoning-model parameters, extended thinking + JSON schema compatibility, thinking-block stripping, timeouts, and error handling, plus provider setup docs in `README.md`.

## Capabilities

### New Capabilities

- `llm-provider-adapter`: Environment-configured Ollama, OpenAI (standard, OpenAI-compatible, and reasoning models), and Anthropic (standard and opt-in extended thinking) LLM transport, request/response normalization, thinking-block cleanup, and token-limit diagnostics.
- `fallback-visibility`: Standardized `fallback` / `fallback_reason` payload contract and server-side reason logging whenever an LLM call fails or fails deterministic output verification.

### Modified Capabilities

<!-- No existing OpenSpec capabilities exist yet in openspec/specs/. -->

## Impact

- **Backend**: New `src/llm.py`.
- **Downstream specs**: `core-play-app`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, and `chess-fundamentals-onboarding` all call `src/llm.py` and follow its `fallback` / `fallback_reason` contract.
- **Tests**: New `src/test_llm_provider.py` using local `ThreadingHTTPServer` fakes for `ollama`, `openai`, and `anthropic`.
- **Docs**: `README.md` environment-variable and provider-configuration reference (Ollama, OpenAI / reasoning models / oMLX, Anthropic / extended thinking).
- **Out of Scope**: Third-party provider SDK dependencies (`openai`, `anthropic`, `httpx`), SSE streaming, and model fine-tuning.
