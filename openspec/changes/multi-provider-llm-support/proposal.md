# Proposal: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Why

Chess Coach Studio currently hardcodes all runtime LLM requests to local Ollama at `http://127.0.0.1:11434/api/` and hardcodes `chess-coach-qwen35:v1` / `chess-coach-qwen35:v2` model names in the web backend and UI. Because this fork is focused on high-quality chess coaching and teaching rather than sub-second local latency, supporting Ollama, OpenAI (including OpenAI-compatible servers such as oMLX, LM Studio, and vLLM), and Anthropic behind the existing transport layer lets anyone use any model and provider they prefer without rewriting callers.

## What Changes

- Extend the shared LLM transport in `src/preflight.py` (`local(route, payload)`) to read `LLM_API` (`ollama` default, `openai`, or `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and optional `LLM_MAX_TOKENS`, keeping default behavior identical when unset.
- Translate Ollama-shaped `chat` and `tags` requests/responses inside `local()` for both `LLM_API=openai` (OpenAI API and OpenAI-compatible servers like oMLX) and `LLM_API=anthropic` (Anthropic Messages API) so all existing callers (`strategic_live.py`, `web_app.py`, `studio_analysis.py`, eval scripts) work unchanged.
- Preserve thinking mode across `openai` and `anthropic` providers (dropping Ollama's `think` field rather than disabling thinking), while stripping `<think>...</think>` text blocks and ignoring Anthropic `thinking` content blocks so verifiers and the UI receive only the final answer.
- Log clearly when `coach_strategic()` receives an empty reply or a reply truncated by the token limit (`done_reason == "length"`), and allow `LLM_MAX_TOKENS` to raise the output budget for thinking models without changing default unset behavior.
- Replace hardcoded `DEFAULT_MODEL` and `chess-coach-qwen35:v2` model-selection checks in `src/web_app.py` and `src/web_ui.html` so `LLM_MODEL` works across Play, PGN Review, and FEN Analyzer.
- Make fallback responses plainly visible in the UI across Play, Hint, PGN Review, and FEN Analyzer, and log the underlying model-call or verification failure reason on the server.
- Add fake-HTTP-server unit tests covering all three providers (`ollama`, `openai`, `anthropic`), run `outputs/v2/strategic_dev_100/` against a configured model to inspect raw coaching answers, and document provider setup in `README.md`.
- Leave `src/teacher.py` untouched (offline training tooling).

## Capabilities

### New Capabilities

- `llm-provider-adapter`: Environment-configured Ollama, OpenAI (and OpenAI-compatible), and Anthropic LLM transport, request/response translation, thinking-block cleanup, token-limit diagnostics, and `LLM_MODEL` propagation across backend and UI.
- `fallback-visibility`: Explicit UI fallback labeling and server-side reason logging whenever an LLM call fails or fails deterministic output verification.

### Modified Capabilities

<!-- No existing OpenSpec capabilities exist yet in openspec/specs/. -->

## Impact

- **Backend**: `src/preflight.py`, `src/strategic_live.py`, `src/web_app.py`, `src/strategic_eval_any.py` (for missing `digest` in OpenAI/Anthropic `/v1/models` responses).
- **Frontend**: `src/web_ui.html` (model default/tab-switch handling and plain fallback banners/badges).
- **Tests & Eval**: New fake-HTTP-server test module (e.g. `src/test_llm_provider.py`) covering Ollama, OpenAI, and Anthropic, updated UI/app regression tests, and `outputs/v2/strategic_dev_100/` run against the configured model.
- **Docs**: `README.md` environment-variable and provider-configuration reference (Ollama, OpenAI / oMLX, Anthropic).
- **Out of Scope**: `src/teacher.py`, UI restyling, model fine-tuning, third-party provider SDK dependencies, and Plan mode (deferred to Phases 2–4).
