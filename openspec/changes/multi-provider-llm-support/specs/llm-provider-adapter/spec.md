# Spec Delta: llm-provider-adapter

## Purpose

Provides an environment-driven LLM transport adapter supporting Ollama, OpenAI (and OpenAI-compatible servers such as oMLX), and Anthropic behind the existing `local(route, payload)` contract without requiring callers to change.

## ADDED Requirements

### Requirement: Environment-driven multi-provider configuration with backward-compatible defaults
The LLM transport MUST read `LLM_API` (default `ollama`; supported values `ollama`, `openai`, `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and optional `LLM_MAX_TOKENS`. When none of these environment variables are set, requests MUST target `http://127.0.0.1:11434/api/` with Ollama's native API and a 180-second timeout, behaving identically to the existing implementation.

#### Scenario: No environment variables set
- **WHEN** `LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, and `LLM_MAX_TOKENS` are all unset
- **THEN** `chat` and `tags` requests are sent to `http://127.0.0.1:11434/api/chat` and `http://127.0.0.1:11434/api/tags` using the native Ollama payload and response format with a 180-second timeout

#### Scenario: Custom base URL, API key, and timeout
- **WHEN** `LLM_BASE_URL`, `LLM_API_KEY`, and `LLM_TIMEOUT` are configured for `openai` or `anthropic`
- **THEN** requests target `LLM_BASE_URL` with the provider's authentication header (`Authorization: Bearer <key>` for `openai`; `x-api-key: <key>` and `anthropic-version` for `anthropic`) and enforce `LLM_TIMEOUT`

#### Scenario: Unsupported provider value
- **WHEN** `LLM_API` is set to an unsupported value outside `ollama`, `openai`, and `anthropic`
- **THEN** the transport raises a clear configuration error naming the invalid value

### Requirement: OpenAI and OpenAI-compatible request translation
When `LLM_API=openai`, the transport MUST translate `chat` to `<base>/v1/chat/completions` and `tags` to `<base>/v1/models` (defaulting `<base>` to `https://api.openai.com` when `LLM_BASE_URL` is unset), mapping `options.temperature` and `options.seed` to top-level fields, `options.num_predict` to `max_tokens`, and `format` (JSON schema) to `response_format`, while dropping Ollama-only fields such as `keep_alive`, `num_ctx`, and `think`.

#### Scenario: Standard OpenAI chat translation
- **WHEN** a caller invokes `chat` with `messages`, `options.temperature`, `options.seed`, `options.num_predict`, `keep_alive`, `num_ctx`, and `think: false` under `LLM_API=openai`
- **THEN** the HTTP request targets `/v1/chat/completions` with top-level `temperature`, `seed`, and `max_tokens`, and omits `options`, `keep_alive`, `num_ctx`, and `think`

#### Scenario: OpenAI structured JSON schema translation
- **WHEN** a caller invokes `chat` with a JSON schema in `format` under `LLM_API=openai`
- **THEN** the HTTP request sends a valid OpenAI `response_format` of type `json_schema` carrying that schema instead of an Ollama `format` field

#### Scenario: OpenAI model list translation
- **WHEN** a caller invokes `tags` under `LLM_API=openai`
- **THEN** the HTTP request issues a `GET` to `/v1/models`

### Requirement: Anthropic Messages API request translation
When `LLM_API=anthropic`, the transport MUST translate `chat` to `POST <base>/v1/messages` and `tags` to `GET <base>/v1/models` (defaulting `<base>` to `https://api.anthropic.com`), sending `x-api-key` and `anthropic-version` headers, moving `system` messages to top-level `system`, mapping `options.temperature` and `options.num_predict` to `temperature` and `max_tokens`, translating JSON-schema `format` requests, and dropping Ollama-only fields.

#### Scenario: Standard Anthropic chat translation
- **WHEN** a caller invokes `chat` with a `system` message, a `user` message, `options.temperature`, `options.num_predict`, and Ollama-only fields under `LLM_API=anthropic`
- **THEN** the HTTP request posts to `/v1/messages` with top-level `system`, non-system `messages`, `max_tokens`, `temperature`, `x-api-key`, and `anthropic-version`, omitting Ollama-only fields

#### Scenario: Anthropic structured JSON schema translation
- **WHEN** a caller invokes `chat` with a JSON schema in `format` under `LLM_API=anthropic`
- **THEN** the request enforces the JSON schema via Anthropic's structured tool/schema mechanism and returns the resulting JSON serialized as a string in `message.content`

#### Scenario: Anthropic model list translation
- **WHEN** a caller invokes `tags` under `LLM_API=anthropic`
- **THEN** the HTTP request issues a `GET` to `/v1/models` with Anthropic headers and normalizes model IDs into `models[].name`

### Requirement: Unified response normalization across providers
For both `openai` and `anthropic`, the transport MUST normalize responses into the shape callers already expect: `message.content`, `eval_count`, `prompt_eval_count`, and `done_reason` (mapping Anthropic `stop_reason == "max_tokens"` to `"length"`) for `chat`, and `models[].name` (plus a safe `digest` string for eval scripts) for `tags`.

#### Scenario: OpenAI chat response normalization
- **WHEN** `/v1/chat/completions` returns `choices[0].message.content`, `choices[0].finish_reason`, and `usage.{prompt_tokens, completion_tokens}`
- **THEN** the adapter returns a dict containing `message.content`, `prompt_eval_count`, `eval_count`, and `done_reason`

#### Scenario: Anthropic chat response normalization
- **WHEN** `/v1/messages` returns text content blocks, `stop_reason`, and `usage.{input_tokens, output_tokens}`
- **THEN** the adapter returns a dict containing `message.content`, `prompt_eval_count`, `eval_count`, and normalized `done_reason`

#### Scenario: Tags response normalization
- **WHEN** `/v1/models` returns `data: [{"id": "model-a"}]` on either `openai` or `anthropic`
- **THEN** the adapter returns `{"models": [{"name": "model-a", "digest": ...}]}` so web model discovery and evaluation scripts work without KeyError

### Requirement: Preserve thinking mode and strip reasoning blocks from final text
In `openai` and `anthropic` modes, the adapter MUST NOT send any parameter to disable thinking mode (dropping Ollama's `think` field instead), and MUST strip `<think>...</think>` blocks (including an unclosed leading `<think>` block) and exclude non-text Anthropic `thinking` content blocks from returned `message.content` so downstream verifiers and UI receive only the final answer.

#### Scenario: Model emits a think block before the answer
- **WHEN** a server returns `"<think>internal reasoning</think>\nWhite develops the knight."`
- **THEN** `message.content` returned to callers is `"White develops the knight."`

#### Scenario: Anthropic returns thinking and text content blocks
- **WHEN** `/v1/messages` returns `[{"type": "thinking", "thinking": "..."}, {"type": "text", "text": "White develops the knight."}]`
- **THEN** `message.content` returned to callers is `"White develops the knight."`

#### Scenario: Unclosed think block consumes the reply
- **WHEN** a server returns `"<think>long reasoning cut off at token limit"` without a closing tag
- **THEN** the stripped content is empty so downstream empty-reply handling and logging trigger cleanly

### Requirement: Empty and token-limit reply diagnostics with optional token-budget override
The strategic coaching path (`coach_strategic()`, defaulting to 240 output tokens when `LLM_MAX_TOKENS` is unset) MUST emit a clear log entry whenever a model reply is empty after stripping or is cut off by the token limit (`done_reason == "length"`). When `LLM_MAX_TOKENS` is set, the adapter MUST apply it as the output token budget so thinking/reasoning models are not starved of tokens.

#### Scenario: Reply truncated at token cap
- **WHEN** a provider returns `done_reason` equal to `"length"` (including Anthropic `stop_reason == "max_tokens"`) in `coach_strategic()`
- **THEN** the server logs a clear warning naming the mode, model, token count, and truncation reason

#### Scenario: Empty reply after stripping
- **WHEN** a provider returns an empty string (or only `<think>` / thinking blocks) in `coach_strategic()`
- **THEN** the server logs a clear warning stating that the model returned an empty reply before falling back

#### Scenario: LLM_MAX_TOKENS raises output budget for thinking models
- **WHEN** `LLM_MAX_TOKENS` is set to `1024`
- **THEN** `openai` and `anthropic` chat requests send `max_tokens: 1024` instead of capping thinking models at 240 tokens

### Requirement: Default model propagation via LLM_MODEL
When `LLM_MODEL` is set, the web backend and UI MUST use `LLM_MODEL` as the default model across Play, PGN Review, and FEN Analyzer instead of falling back to hardcoded `chess-coach-qwen35:v1` or auto-switching to `chess-coach-qwen35:v2`.

#### Scenario: LLM_MODEL set on startup and tab switch
- **WHEN** `LLM_MODEL` is set to any Ollama, OpenAI, oMLX, or Anthropic model identifier and the user opens Play, switches to PGN Review, or runs FEN Analyzer
- **THEN** the configured `LLM_MODEL` is selected by default and tab switching does not overwrite it with `chess-coach-qwen35:v2`

#### Scenario: LLM_MODEL unset preserves existing model preference
- **WHEN** `LLM_MODEL` is unset and local Ollama models are installed
- **THEN** existing default model selection and `v1`/`v2` coexistence behavior remain unchanged

### Requirement: Error and timeout propagation
HTTP error responses and socket/request timeouts MUST raise descriptive errors across `ollama`, `openai`, and `anthropic` modes so callers can log the exact cause and degrade cleanly to deterministic fallbacks.

#### Scenario: Upstream HTTP error
- **WHEN** any configured provider returns an HTTP 4xx or 5xx error body
- **THEN** the adapter raises an exception containing the HTTP status and response detail

#### Scenario: Request exceeds LLM_TIMEOUT
- **WHEN** any configured provider fails to respond within `LLM_TIMEOUT` seconds
- **THEN** the adapter aborts the request and raises a timeout error

### Requirement: Offline training tooling isolation
`src/teacher.py` MUST NOT be modified by this change.

#### Scenario: Teacher script remains unchanged
- **WHEN** this change is complete
- **THEN** `src/teacher.py` retains its existing implementation and URL untouched
