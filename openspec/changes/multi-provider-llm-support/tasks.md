# Tasks: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## 1. Environment-Driven Multi-Provider Adapter

- [ ] 1.1 Implement `LLM_API` (`ollama`, `openai`, `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and optional `LLM_MAX_TOKENS` helpers plus OpenAI (`/v1/chat/completions`, `/v1/models`, `response_format`) and Anthropic (`/v1/messages`, `/v1/models`, top-level `system`, `x-api-key` + `anthropic-version`, forced-tool JSON schema, `thinking`-block exclusion, `max_tokens` -> `length` normalization) translation inside `src/preflight.py`, dropping Ollama's `think` field so thinking mode stays enabled, stripping `<think>...</think>` blocks, and leaving `src/teacher.py` untouched. Verify default unset-env behavior matches existing Ollama behavior.
- [ ] 1.2 Add unit tests in `src/test_llm_provider.py` using a local fake HTTP server (`ThreadingHTTPServer`) covering all three modes (`ollama`, `openai`, `anthropic`): standard chat (asserting `think` is dropped and no thinking-disable flag is sent in `openai`/`anthropic`), tags, JSON schema `format` translation, `<think>` stripping and Anthropic `thinking` content-block filtering, `LLM_MAX_TOKENS` override, auth headers (`Bearer` and `x-api-key`), HTTP error responses, request timeouts, invalid `LLM_API` value, and unset-env defaults. Verify with `python -B -m unittest src/test_llm_provider.py`.

## 2. Model Configuration, Logging, and Plain Fallback Visibility

- [ ] 2.1 Update `src/strategic_live.py` to log clearly when a reply is empty after stripping, truncated by the token limit (`done_reason == "length"`), or rejected by verification, and include `fallback_reason` in returned payloads. Verify with unit tests in `src/test_strategic_live.py` using `assertLogs`.
- [ ] 2.2 Update `src/web_app.py` to honor `LLM_MODEL` across `_default_model()`, `installed_models()`, `/api/pgn/start`, and `/api/fen/analyze` (replacing hardcoded `DEFAULT_MODEL` / `chess-coach-qwen35:v2` overrides when `LLM_MODEL` is set), and add `fallback: true`, `fallback_reason`, and server logging to `coach_tactical()` fallback paths. Verify with unit tests in `src/test_web_app.py`.
- [ ] 2.3 Update `src/web_ui.html` so tab switching respects `LLM_MODEL` instead of overriding it with `chess-coach-qwen35:v2`, and display a plain, unmistakable fallback indicator (with reason) in Play coaching cards, Hint cards, PGN inspector, and FEN inspector whenever `fallback` is true. Verify with `node src/test_web_ui.cjs` (extended with fallback and `LLM_MODEL` assertions).

## 3. Evaluation Run, Documentation, and Phase 1 Verification

- [ ] 3.1 Verify `src/strategic_eval_any.py` runs cleanly with `LLM_API=openai` and `LLM_API=anthropic` (handling missing `digest` / `remote_model` gracefully) and run the 100 frozen prompts in `outputs/v2/strategic_dev_100/` against the configured model into a separate output directory, surfacing a sample of raw answers across all 5 modes for manual review.
- [ ] 3.2 Document `LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and `LLM_MAX_TOKENS` in `README.md` with working examples for Ollama, OpenAI, oMLX (OpenAI-compatible), and Anthropic, and verify the documented launch commands run as written.
- [ ] 3.3 Run the full existing Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`) and confirm zero regressions before stopping for user review.
