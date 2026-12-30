# Tasks: Multi-Provider LLM Support (Ollama, OpenAI, Anthropic)

## 1. Environment-Driven Multi-Provider Adapter

- [ ] 1.1 Create `src/llm.py` implementing environment helpers (`LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, `LLM_MAX_TOKENS`, `LLM_REASONING_MODEL`, `LLM_REASONING_EFFORT`, `LLM_ANTHROPIC_THINKING_BUDGET`), `strip_thinking()`, `log_fallback()`, `list_models()`, and `chat()` across `ollama`, `openai` (standard + reasoning-model `max_completion_tokens`/omitted `temperature`/optional `reasoning_effort` + `response_format` JSON schema), and `anthropic` (top-level `system`, `x-api-key` + `anthropic-version`, forced-tool JSON schema in standard mode, opt-in extended thinking with `output_config.format` JSON schema compatibility, `thinking`-block exclusion, and `max_tokens` -> `length` normalization).

## 2. Fake-HTTP-Server Unit Tests and Diagnostics

- [ ] 2.1 Add comprehensive unit tests in `src/test_llm_provider.py` using a local `ThreadingHTTPServer` covering all three providers (`ollama`, `openai`, `anthropic`): standard chat (asserting thinking is never disabled), OpenAI reasoning-model parameter translation (`o3`/`gpt-5`/`LLM_REASONING_MODEL=1`), Anthropic extended thinking + JSON schema compatibility, standard Anthropic forced-tool JSON schema, `<think>` stripping (closed and unclosed) and Anthropic `thinking` content-block filtering, `LLM_MAX_TOKENS` override, `list_models()`, auth headers, HTTP 4xx/5xx error propagation, request timeouts, invalid `LLM_API`, and `log_fallback()` output (`assertLogs`).

## 3. Documentation and Verification

- [ ] 3.1 Document all `LLM_*` environment variables in `README.md` with ready-to-run examples for Ollama, OpenAI (including reasoning models), oMLX / OpenAI-compatible servers, and Anthropic (standard and extended thinking).
- [ ] 3.2 Run `python -B -m unittest discover -s src -q` and confirm all Phase 1–2 tests pass before stopping for user review.
