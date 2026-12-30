# Spec Delta: llm-provider-adapter

## Purpose

Provides a zero-SDK, environment-driven LLM transport adapter (`src/llm.py`) supporting Ollama, OpenAI (standard, OpenAI-compatible servers such as oMLX, and reasoning models), and Anthropic (standard and opt-in extended thinking) behind a single normalized `chat()` / `list_models()` contract.

## ADDED Requirements

### Requirement: Environment-driven multi-provider configuration
The LLM transport MUST read `LLM_API` (default `ollama`; supported values `ollama`, `openai`, `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, optional `LLM_MAX_TOKENS`, optional `LLM_REASONING_MODEL` / `LLM_REASONING_EFFORT`, and optional `LLM_ANTHROPIC_THINKING_BUDGET` at call time. When unset, requests MUST target `http://127.0.0.1:11434/api/` using Ollama's native API with a 180-second timeout.

#### Scenario: Default unset environment targets local Ollama
- **WHEN** all `LLM_*` environment variables are unset
- **THEN** `chat()` and `list_models()` target `http://127.0.0.1:11434/api/chat` and `http://127.0.0.1:11434/api/tags` with a 180-second timeout and no proxy override on loopback

#### Scenario: Custom base URL, API key, and timeout
- **WHEN** `LLM_BASE_URL`, `LLM_API_KEY`, and `LLM_TIMEOUT` are configured for `openai` or `anthropic`
- **THEN** requests target `LLM_BASE_URL` (without doubling `/v1`) with the provider's authentication header (`Authorization: Bearer <key>` for `openai`; `x-api-key: <key>` and `anthropic-version` for `anthropic`) and enforce `LLM_TIMEOUT`

#### Scenario: Unsupported provider value
- **WHEN** `LLM_API` is set to a value outside `ollama`, `openai`, and `anthropic`
- **THEN** the transport raises a clear configuration error naming the invalid value

### Requirement: OpenAI, OpenAI-compatible, and reasoning-model request translation
When `LLM_API=openai`, the transport MUST translate `chat()` to `POST <base>/v1/chat/completions` and `list_models()` to `GET <base>/v1/models` (defaulting `<base>` to `https://api.openai.com`). For standard models it MUST send `max_tokens` and optional `temperature`/`seed`; for OpenAI reasoning models (`o1*`, `o3*`, `o4*`, `gpt-5*`, or `LLM_REASONING_MODEL=1`) it MUST send `max_completion_tokens`, omit `temperature`, and forward optional `reasoning_effort` when `LLM_REASONING_EFFORT` is set. Structured `json_schema` requests MUST map to `response_format` of type `json_schema`.

#### Scenario: Standard OpenAI / oMLX chat translation
- **WHEN** `chat()` is called with a standard model name, `temperature`, `seed`, and `max_tokens` under `LLM_API=openai`
- **THEN** the HTTP request posts to `/v1/chat/completions` with `temperature`, `seed`, and `max_tokens` and sends no thinking-disable parameter

#### Scenario: OpenAI reasoning model parameter translation
- **WHEN** `chat()` is called with `model="o3"` or `model="gpt-5"` (or `LLM_REASONING_MODEL=1`), `temperature=0.2`, `max_tokens=400`, and `LLM_REASONING_EFFORT=medium`
- **THEN** the HTTP request sends `max_completion_tokens: 400` and `reasoning_effort: "medium"`, and omits both `max_tokens` and `temperature`

#### Scenario: OpenAI structured JSON schema translation
- **WHEN** `chat()` is called with `json_schema` under `LLM_API=openai`
- **THEN** the HTTP request sends `response_format` of type `json_schema` carrying that schema

### Requirement: Anthropic Messages API and extended-thinking translation
When `LLM_API=anthropic`, the transport MUST translate `chat()` to `POST <base>/v1/messages` and `list_models()` to `GET <base>/v1/models` (defaulting `<base>` to `https://api.anthropic.com`), moving `system` messages to top-level `system` and sending `x-api-key` and `anthropic-version` headers. In standard mode, `json_schema` MUST use a single forced tool `input_schema`; when `LLM_ANTHROPIC_THINKING_BUDGET` is set to a positive integer, the request MUST enable `thinking: {"type": "enabled", "budget_tokens": N}`, omit `temperature`, ensure `max_tokens > N`, and use Anthropic structured JSON output (`output_config.format`) instead of forced `tool_choice` so extended thinking and JSON schemas remain compatible.

#### Scenario: Standard Anthropic chat and JSON schema translation
- **WHEN** `chat()` is called with a `system` message, a `user` message, and `json_schema` while `LLM_ANTHROPIC_THINKING_BUDGET` is unset
- **THEN** the request posts to `/v1/messages` with top-level `system`, forced tool `input_schema`, and returns the serialized JSON tool input in `content`

#### Scenario: Anthropic extended thinking with JSON schema
- **WHEN** `LLM_ANTHROPIC_THINKING_BUDGET=2048` is set and `chat()` is called with `temperature=0.2`, `max_tokens=400`, and `json_schema`
- **THEN** the request includes `thinking: {"type": "enabled", "budget_tokens": 2048}`, omits `temperature`, sets `max_tokens >= 2448`, uses `output_config.format` (never forced `tool_choice`), and excludes returned `thinking` blocks from `content`

### Requirement: Unified response normalization and thinking-block stripping
Across `ollama`, `openai`, and `anthropic`, `chat()` MUST return normalized `content`, `eval_count`, `prompt_eval_count`, `done_reason` (mapping Anthropic `stop_reason == "max_tokens"` to `"length"`), and `tool_calls`. It MUST strip `<think>...</think>` blocks (including an unclosed leading `<think>` block) and exclude Anthropic `thinking` content blocks from `content`.

#### Scenario: Model emits a think block before the answer
- **WHEN** any provider returns `"<think>internal reasoning</think>\nWhite develops the knight."`
- **THEN** `content` returned to callers is `"White develops the knight."`

#### Scenario: Unclosed think block consumes the reply
- **WHEN** a provider returns `"<think>long reasoning cut off at token limit"` without a closing tag
- **THEN** stripped `content` is `""` so downstream empty-reply logging and fallback trigger cleanly

#### Scenario: LLM_MAX_TOKENS raises output budget
- **WHEN** `LLM_MAX_TOKENS` is set to `1024`
- **THEN** `chat()` uses `1024` as the output token budget across providers

### Requirement: Error and timeout propagation
HTTP error responses and socket/request timeouts MUST raise descriptive errors containing the HTTP status and response detail across `ollama`, `openai`, and `anthropic` modes so callers can log the exact cause and degrade cleanly to deterministic fallbacks.

#### Scenario: Upstream HTTP error
- **WHEN** any configured provider returns an HTTP 4xx or 5xx error body
- **THEN** the adapter raises an exception containing the HTTP status and response body excerpt

#### Scenario: Request exceeds LLM_TIMEOUT
- **WHEN** any configured provider fails to respond within `LLM_TIMEOUT` seconds
- **THEN** the adapter aborts the request and raises a timeout error
