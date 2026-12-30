# Design: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Context

See `proposal.md` for motivation. This is Phase 2 of the greenfield chess teaching system. Every LLM-powered coaching feature calls a single shared client (`src/llm.py`) so provider selection, authentication, reasoning-model quirks, thinking-block stripping, and fallback logging are implemented once and tested thoroughly with local fake HTTP servers.

## Goals / Non-Goals

**Goals:**
- Support `ollama`, `openai` (OpenAI API, reasoning models, and OpenAI-compatible servers like oMLX, LM Studio, vLLM, OpenRouter), and `anthropic` (standard and opt-in extended thinking) using only Python stdlib `urllib.request` + `logging`.
- Read environment configuration at call time so tests can patch `os.environ` cleanly without module reloads.
- Keep thinking mode enabled and cleanly strip `<think>...</think>` blocks and Anthropic `thinking` content blocks before verification or UI display.
- Handle real-world reasoning-model API rules (`max_completion_tokens` / omitted `temperature` on OpenAI `o1`/`o3`/`o4`/`gpt-5`; opt-in `thinking` + non-forced-tool JSON schema on Anthropic).
- Define a reusable fallback result/logging helper so all downstream coaching endpoints emit uniform `fallback: bool` and `fallback_reason: str` fields.

**Non-Goals:**
- Adding streaming SSE support (all coaching requests are short non-streaming turns).
- Introducing third-party SDKs (`openai`, `anthropic`, `httpx`, `requests`).

## Decisions

### 1. Clean stdlib transport module (`src/llm.py`)
- **Environment variables (read at call time)**:
  - `LLM_API`: `"ollama"` (default), `"openai"`, or `"anthropic"`
  - `LLM_BASE_URL`: defaults to `http://127.0.0.1:11434` (`ollama`), `https://api.openai.com` (`openai`), or `https://api.anthropic.com` (`anthropic`); normalize trailing slashes and avoid doubling `/v1` if already present
  - `LLM_API_KEY`: optional Bearer token (`openai`) or `x-api-key` (`anthropic`)
  - `LLM_MODEL`: default model name exposed via `default_model()`
  - `LLM_TIMEOUT`: socket timeout in seconds (default `180`)
  - `LLM_MAX_TOKENS`: optional positive int overriding caller `max_tokens` so thinking/reasoning models are not starved of output budget
  - `LLM_REASONING_MODEL`: optional `"1"`/`"true"` override forcing OpenAI reasoning-model parameter translation (in addition to automatic model-name prefix detection for `o1`, `o3`, `o4`, `gpt-5`)
  - `LLM_REASONING_EFFORT`: optional `"low" | "medium" | "high"` forwarded as `reasoning_effort` for OpenAI reasoning models
  - `LLM_ANTHROPIC_THINKING_BUDGET`: optional positive int enabling Anthropic extended thinking (`thinking: {"type": "enabled", "budget_tokens": N}`)
- **Proxy handling**: Bypass environment proxies (`ProxyHandler({})`) for `127.0.0.1` / `localhost` loopback URLs, and respect standard environment proxies for remote HTTPS endpoints.
- **Public API**:
  - `chat(messages, *, model=None, temperature=None, max_tokens=None, seed=None, json_schema=None, tools=None) -> dict` returning `{"content": str, "eval_count": int | None, "prompt_eval_count": int | None, "done_reason": str, "tool_calls": list[dict]}`.
  - `list_models() -> list[dict]` returning `[{"name": str, "id": str}]` (falling back to `[LLM_MODEL]` if `/v1/models` fails on a custom proxy while `LLM_MODEL` is configured).
  - `strip_thinking(text: str) -> str` removing `<think>...</think>` blocks and any unclosed leading `<think>...` block.
  - `log_fallback(mode: str, model: str, reason: str)` emitting a structured warning on the `chess_coach` logger.

### 2. Provider request & response translation
- **`LLM_API=ollama`**:
  - `chat` -> `POST <base>/api/chat` with `stream: False`, `messages`, `model`, `options` (`temperature`, `seed`, `num_predict`), optional `format: json_schema`, optional `tools` (Ollama function format). Does NOT send `think: false`.
  - `list_models` -> `GET <base>/api/tags`.
  - Strip `<think>...</think>` from `message.content` and normalize `done_reason`, `eval_count`, `prompt_eval_count`, and `message.tool_calls`.
- **`LLM_API=openai`**:
  - Headers: `Content-Type: application/json`, plus `Authorization: Bearer <LLM_API_KEY>` when set.
  - `chat` -> `POST <base>/v1/chat/completions`:
    - Standard models: send `max_tokens`, `temperature` (if set), `seed` (if set).
    - Reasoning models (`is_openai_reasoning_model(model)` — prefix `o1`, `o3`, `o4`, `gpt-5` or `LLM_REASONING_MODEL=1`): send `max_completion_tokens` instead of `max_tokens`, omit `temperature`, and include `reasoning_effort` if `LLM_REASONING_EFFORT` is set.
    - `json_schema`: send `response_format: {"type": "json_schema", "json_schema": {"name": "chess_coach_response", "strict": True, "schema": json_schema}}`.
    - `tools`: send `tools: [{"type": "function", "function": {...}}]` (fully exercised in Phase 8).
  - Normalize `choices[0].message.content` (stripped of `<think>`), `choices[0].finish_reason` -> `done_reason`, `usage.{completion_tokens, prompt_tokens}`, and `choices[0].message.tool_calls`.
  - `list_models` -> `GET <base>/v1/models`.
- **`LLM_API=anthropic`**:
  - Headers: `Content-Type: application/json`, `x-api-key: <LLM_API_KEY>`, `anthropic-version: <ANTHROPIC_VERSION or 2023-06-01>`.
  - `chat` -> `POST <base>/v1/messages`:
    - Extract `role == "system"` messages into top-level `system` string (joined with `\n\n`); keep `user`/`assistant` turns in `messages`.
    - `max_tokens`: resolved from `LLM_MAX_TOKENS`, caller `max_tokens`, or default `1024` (required by Anthropic).
    - **When `LLM_ANTHROPIC_THINKING_BUDGET` is unset/0 (standard mode)**:
      - Forward `temperature` if set.
      - If `json_schema` is set (and no custom `tools`): enforce schema via single forced tool `tools: [{"name": "chess_coach_response", "description": "Return structured chess coaching JSON", "input_schema": json_schema}]` + `tool_choice: {"type": "tool", "name": "chess_coach_response"}`, serializing the returned `tool_use.input` into `content`.
    - **When `LLM_ANTHROPIC_THINKING_BUDGET > 0` (extended thinking mode)**:
      - Send `thinking: {"type": "enabled", "budget_tokens": budget}`, omit `temperature`, and bump `max_tokens` to at least `budget + caller_budget` so final answer tokens are never starved.
      - Do **not** use forced `tool_choice: {"type": "tool"}` (Anthropic rejects forced tool use under extended thinking); instead pass `output_config: {"format": {"type": "json_schema", "schema": json_schema}}` when `json_schema` is requested (and parse text blocks cleanly).
  - Response normalization: ignore `type == "thinking"` blocks, concatenate `type == "text"` blocks (and run `strip_thinking`), extract `type == "tool_use"` blocks into `tool_calls`, map `usage.{output_tokens, input_tokens}`, and map `stop_reason == "max_tokens"` -> `done_reason = "length"`.
  - `list_models` -> `GET <base>/v1/models`.

### 3. Standardized fallback visibility & diagnostics
- Every coaching function in Phases 4–9 checks `done_reason == "length"` and empty stripped `content`, logs a clear warning via `log_fallback(mode, model, reason)` naming the mode, model, token count, and failure/verification errors, and returns `{"fallback": True, "fallback_reason": reason, ...}` so the UI (`src/web_ui.html`) always renders an unmistakable fallback badge/banner.

## Risks / Trade-offs

- **[Custom OpenAI-compatible proxies rejecting `strict: true` or `max_completion_tokens`]** → Only switch to `max_completion_tokens` for explicit reasoning-model prefixes or `LLM_REASONING_MODEL=1`, and include full HTTP status + response body in raised exceptions so provider mismatches are immediately visible in server logs.
- **[Extended thinking consuming the entire `max_tokens` budget]** → Bumping `max_tokens` above `LLM_ANTHROPIC_THINKING_BUDGET`, honoring `LLM_MAX_TOKENS`, and logging `done_reason == "length"` / empty stripped replies prevents silent truncation.
