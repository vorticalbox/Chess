# Design: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## Context

See `proposal.md` for motivation. Today `src/preflight.py::local(route, payload)` constructs a direct `urllib.request.Request("http://127.0.0.1:11434/api/" + route, ...)` with a hardcoded 180s timeout. Every runtime and eval caller imports `local` from `src/preflight.py`:
- `src/strategic_live.py` (`coach_strategic`, default `num_predict=240`)
- `src/web_app.py` (`call_ollama`, `installed_models`, `_default_model`, `/api/pgn/start`, `/api/fen/analyze`)
- `src/eval_ollama.py` and `src/strategic_eval_any.py` (eval runners; note `strategic_eval_any.py` reads `info["digest"]` from `local("tags")`)
- `src/web_ui.html` (auto-switches `#modelSelect` from `chess-coach-qwen35:v1` to `chess-coach-qwen35:v2` when leaving the Play tab, and renders subtle fallback text in `renderCoachFeed`, PGN inspector, and FEN inspector).

Because this project is a coaching and teaching system rather than a latency-constrained local benchmark, users should be free to point it at Ollama, OpenAI (or any OpenAI-compatible local/hosted endpoint like oMLX, LM Studio, vLLM, OpenRouter), or Anthropic Claude, including thinking/reasoning models.

## Goals / Non-Goals

**Goals:**
- Keep all provider translation strictly inside `src/preflight.py` (plus small model-default and fallback-logging updates in `src/strategic_live.py`, `src/web_app.py`, `src/web_ui.html`, and `src/strategic_eval_any.py`).
- Preserve byte-for-byte default behavior when no `LLM_*` environment variables are set.
- Support `ollama`, `openai` (OpenAI + OpenAI-compatible servers), and `anthropic` using only Python stdlib `urllib.request` + `logging` (zero new packages).
- Keep thinking mode enabled while cleanly stripping `<think>...</think>` text blocks and Anthropic `thinking` content blocks before verification or UI display.

**Non-Goals:**
- Refactoring `src/teacher.py` (explicitly excluded offline training script).
- Adding streaming SSE support (all callers pass `stream=False`).
- Introducing third-party SDKs (`openai`, `anthropic`, `httpx`, `requests`).
- Restyling the UI beyond a clear, unmistakable fallback indicator matching the existing CSS palette.

## Decisions

### 1. Centralize provider translation in `src/preflight.py`
- **Decision**: Read `LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and optional `LLM_MAX_TOKENS` at call time via small helpers in `src/preflight.py` (so tests can patch `os.environ` without module reloads).
- **Default base URLs when `LLM_BASE_URL` is unset**:
  - `ollama` -> `http://127.0.0.1:11434` (requests hit `<base>/api/<route>`)
  - `openai` -> `https://api.openai.com` (requests hit `<base>/v1/chat/completions` and `<base>/v1/models`; avoid doubling `/v1` if `LLM_BASE_URL` already ends with `/v1`)
  - `anthropic` -> `https://api.anthropic.com` (requests hit `<base>/v1/messages` and `<base>/v1/models`; avoid doubling `/v1` if `LLM_BASE_URL` already ends with `/v1`)
- **Proxy handling**: Keep loopback `ProxyHandler({})` for `127.0.0.1`/`localhost` URLs (matching existing Ollama behavior), and allow standard environment proxies for remote HTTPS endpoints (OpenAI/Anthropic cloud APIs).

### 2. Request & response translation for `LLM_API=openai`
- Headers: `Content-Type: application/json`, plus `Authorization: Bearer <LLM_API_KEY>` when `LLM_API_KEY` is non-empty.
- `chat` -> `POST /v1/chat/completions`:
  - Map `options.temperature` -> `temperature`, `options.seed` -> `seed`, `options.num_predict` (overridden by `LLM_MAX_TOKENS` if set) -> `max_tokens`.
  - Drop Ollama-only keys: `options`, `keep_alive`, `num_ctx`, `think`.
  - Map `format` (dict JSON schema) -> `response_format: {"type": "json_schema", "json_schema": {"name": "chess_coach_response", "strict": True, "schema": schema}}`.
- Response normalization:
  - `choices[0].message.content` (default `""` if `None`, stripped of `<think>...</think>`) -> `message.content`
  - `usage.completion_tokens` -> `eval_count`, `usage.prompt_tokens` -> `prompt_eval_count`, `choices[0].finish_reason` -> `done_reason`.
- `tags` -> `GET /v1/models`:
  - Map each `item["id"]` -> `{"name": item["id"], "digest": item.get("digest", item["id"])}`.

### 3. Request & response translation for `LLM_API=anthropic`
- Headers: `Content-Type: application/json`, `x-api-key: <LLM_API_KEY>`, `anthropic-version: 2023-06-01` (allow optional `ANTHROPIC_VERSION` override if ever needed, defaulting to `2023-06-01`).
- `chat` -> `POST /v1/messages`:
  - Extract any `role == "system"` messages into a single top-level `system` string (joined with `\n\n`); pass remaining `user`/`assistant` messages in `messages`.
  - Map `options.temperature` -> `temperature` (omit if unset), `options.num_predict` (or `LLM_MAX_TOKENS` if set, with a safe positive fallback e.g. `1024` if neither is provided since Anthropic requires `max_tokens`) -> `max_tokens`.
  - Drop Ollama-only / unsupported keys: `options`, `keep_alive`, `num_ctx`, `seed`, `think`, `stream`.
  - **JSON schema (`format`)**: When `format` is a dict JSON schema, attach a single tool definition `tools: [{"name": "chess_coach_response", "description": "Return structured chess coaching JSON", "input_schema": schema}]` with `tool_choice: {"type": "tool", "name": "chess_coach_response"}`. On response, extract the `tool_use` block's `input` dict and `json.dumps()` it into `message.content`.
    - *Alternative considered*: Anthropic `output_config.format` JSON schema. Forced single-tool `input_schema` is chosen as the primary mechanism because it works consistently across all Claude model generations and proxies while producing guaranteed schema-shaped JSON.
- Response normalization:
  - When no `tool_use` block is used, concatenate all `content[]` blocks with `type == "text"` (ignoring `type == "thinking"` blocks), then run the `<think>...</think>` regex stripper and `.strip()`.
  - `usage.output_tokens` -> `eval_count`, `usage.input_tokens` -> `prompt_eval_count`.
  - `stop_reason` -> `done_reason`, mapping `"max_tokens"` -> `"length"` so downstream truncation diagnostics work identically across Ollama, OpenAI, and Anthropic.
- `tags` -> `GET /v1/models`:
  - Map each `item["id"]` -> `{"name": item["id"], "digest": item.get("digest", item["id"])}`. If `/v1/models` fails on a custom proxy and `LLM_MODEL` is set, `installed_models()` still exposes `[LLM_MODEL]`.

### 4. Preserving thinking mode and token budget (`LLM_MAX_TOKENS`)
- **Decision**: Do NOT disable thinking mode on `openai` or `anthropic` providers. Drop Ollama's `think` key during translation so servers/models keep their normal thinking behavior, and strip `<think>...</think>` (and exclude Anthropic `thinking` blocks) from `message.content`.
- **Token budget**: Because thinking models may spend reasoning tokens within `max_tokens` and coaching quality matters more than ultra-low latency, support optional `LLM_MAX_TOKENS` (integer) to override `max_tokens` when set, while keeping caller defaults (`240` in `coach_strategic`, `380`/`420` in `coach_tactical`) unchanged when unset.

### 5. `LLM_MODEL` resolution and plain fallback visibility
- Expose `default_model()` in `src/preflight.py` reading `os.getenv("LLM_MODEL")`.
- In `src/web_app.py`: `_default_model()`, `/api/pgn/start`, and `/api/fen/analyze` prefer `LLM_MODEL` when set, falling back to existing `v1`/`v2` defaults only when `LLM_MODEL` is unset. Include `llm_api` and `default_model` in `/api/status` so `src/web_ui.html` never overrides an explicit `LLM_MODEL` on tab switch.
- Use Python `logging` (`chess_coach` logger) in `coach_strategic()` and `coach_tactical()` to log empty replies, `done_reason == "length"` truncations, model-call exceptions, and verification errors.
- Return `"fallback": bool` and `"fallback_reason": str` on both `coach_strategic()` and `coach_tactical()`, and display a clear, plain fallback indicator in Play, Hint, PGN, and FEN UI cards whenever `fallback === true`.

## Risks / Trade-offs

- **[Provider-specific `response_format` / `max_tokens` quirks]** → OpenAI reasoning models (e.g. `o1`/`o3`/`gpt-5`) sometimes prefer `max_completion_tokens` or reject `temperature` when reasoning is enabled, and some OpenAI-compatible servers reject `strict: true` in `json_schema`. Keep request translation clean and documented, log HTTP error bodies verbatim so any provider mismatch is immediately visible, and verify against real endpoints during eval.
- **[240-token cap with thinking enabled in `coach_strategic()`]** → Reasoning tokens can consume a 240-token budget before the final answer finishes; logging `done_reason == "length"` and empty stripped replies plus providing optional `LLM_MAX_TOKENS` lets users give thinking models plenty of room without breaking zero-env Ollama defaults.
- **[Anthropic `temperature` + extended thinking]** → Anthropic models with extended thinking enabled require default temperature (omitted or `1`); if a user configures a thinking Claude model, documenting this nuance and keeping error logs verbose avoids silent failures.
