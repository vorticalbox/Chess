# Spec Delta: llm-provider-adapter

## Purpose

Provides an environment-driven `CoachLLM` transport layer built on Laravel Go's AI SDK (`go.laravel.com/ai`) supporting Ollama, OpenAI (standard, OpenAI-compatible servers such as oMLX, and reasoning models), and Anthropic (standard and opt-in extended thinking) behind a single normalized `Chat` / `ListModels` Go interface.

## ADDED Requirements

### Requirement: Environment-driven multi-provider configuration
The `CoachLLM` layer MUST read `LLM_API` (default `ollama`; supported values `ollama`, `openai`, `anthropic`), `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, optional `LLM_MAX_TOKENS`, optional `LLM_REASONING_MODEL` / `LLM_REASONING_EFFORT`, and optional `LLM_ANTHROPIC_THINKING_BUDGET`. When unset, requests MUST target `http://127.0.0.1:11434` using Ollama with a 180-second timeout. `Chat` MUST accept `ChatRequest{Model, System, Messages, MaxTokens, Temperature, Seed, JSONSchema, Tools}` with caller default `MaxTokens=512` unless `LLM_MAX_TOKENS` is set. If `LLM_MODEL` is blank, `DefaultModel()` MUST use the first discovered model, or remain empty so callers can fall back with `"no LLM model configured"`.

#### Scenario: Default unset environment targets local Ollama
- **WHEN** all `LLM_*` environment variables are unset
- **THEN** `Chat` and `ListModels` target local Ollama at `http://127.0.0.1:11434` with a 180-second timeout and no proxy override on loopback

#### Scenario: Blank LLM_MODEL uses first discovered model
- **WHEN** `LLM_MODEL` is blank and `ListModels` returns at least one model
- **THEN** `DefaultModel()` equals that first model name

#### Scenario: Custom base URL, API key, and timeout
- **WHEN** `LLM_BASE_URL`, `LLM_API_KEY`, and `LLM_TIMEOUT` are configured for `openai` or `anthropic`
- **THEN** requests target `LLM_BASE_URL` (without doubling `/v1`) with the provider's authentication header (`Authorization: Bearer <key>` for `openai`; `x-api-key: <key>` and `anthropic-version` for `anthropic`) and enforce `LLM_TIMEOUT`

#### Scenario: Unsupported provider value
- **WHEN** `LLM_API` is set to a value outside `ollama`, `openai`, and `anthropic`
- **THEN** configuration initialization returns a clear error naming the invalid value

### Requirement: OpenAI, OpenAI-compatible, and reasoning-model request compatibility
When `LLM_API=openai`, the adapter MUST target `<base>/v1/chat/completions` and `<base>/v1/models` (defaulting `<base>` to `https://api.openai.com`). For standard models it MUST send `max_tokens` and optional `temperature`/`seed`; for OpenAI reasoning models (`o1*`, `o3*`, `o4*`, `gpt-5*`, or `LLM_REASONING_MODEL=1`) it MUST send `max_completion_tokens`, omit `temperature`, and forward optional `reasoning_effort` when `LLM_REASONING_EFFORT` is set. Structured `json_schema` requests MUST send a `json_schema` response format.

#### Scenario: Standard OpenAI / oMLX chat request
- **WHEN** `Chat` is called with a standard model name, `temperature`, `seed`, and `max_tokens` under `LLM_API=openai`
- **THEN** the outbound HTTP request posts to `/v1/chat/completions` with `temperature`, `seed`, and `max_tokens` and sends no thinking-disable parameter

#### Scenario: OpenAI reasoning model parameter compatibility
- **WHEN** `Chat` is called with `model="o3"` or `model="gpt-5"` (or `LLM_REASONING_MODEL=1`), `temperature=0.2`, `max_tokens=400`, and `LLM_REASONING_EFFORT=medium`
- **THEN** the outbound HTTP request sends `max_completion_tokens: 400` and `reasoning_effort: "medium"`, and omits both `max_tokens` and `temperature`

#### Scenario: OpenAI structured JSON schema request
- **WHEN** `Chat` is called with a JSON schema under `LLM_API=openai`
- **THEN** the outbound HTTP request requests structured JSON matching that schema

### Requirement: Anthropic Messages API and extended-thinking compatibility
When `LLM_API=anthropic`, the adapter MUST target `<base>/v1/messages` and `<base>/v1/models` (defaulting `<base>` to `https://api.anthropic.com`), placing system instructions in top-level `system` with `x-api-key` and `anthropic-version` headers. When `LLM_ANTHROPIC_THINKING_BUDGET` is set to a positive integer, the request MUST enable `thinking: {"type": "enabled", "budget_tokens": N}`, omit `temperature`, ensure `max_tokens > N`, and use Anthropic structured JSON output (`output_config.format`) instead of forced `tool_choice` so extended thinking and JSON schemas remain compatible.

#### Scenario: Standard Anthropic chat and JSON schema request
- **WHEN** `Chat` is called with system and user messages plus a JSON schema while `LLM_ANTHROPIC_THINKING_BUDGET` is unset
- **THEN** the request posts to `/v1/messages` with top-level `system` and returns valid schema-conforming JSON in `Content`

#### Scenario: Anthropic extended thinking with JSON schema
- **WHEN** `LLM_ANTHROPIC_THINKING_BUDGET=2048` is set and `Chat` is called with `temperature=0.2`, `max_tokens=400`, and a JSON schema
- **THEN** the outbound request includes `thinking: {"type": "enabled", "budget_tokens": 2048}`, omits `temperature`, sets `max_tokens >= 2448`, uses `output_config.format` (never forced `tool_choice`), and excludes returned `thinking` blocks from `Content`

### Requirement: Unified response normalization and thinking-block stripping
Across `ollama`, `openai`, and `anthropic`, `Chat` MUST return normalized `Content`, `EvalCount`, `PromptEvalCount`, `DoneReason` (mapping Anthropic `stop_reason == "max_tokens"` to `"length"`), and `ToolCalls`. It MUST strip `<think>...</think>` blocks (including an unclosed leading `<think>` block) and exclude Anthropic `thinking` content blocks from `Content`.

#### Scenario: Model emits a think block before the answer
- **WHEN** any provider returns `"<think>internal reasoning</think>\nWhite develops the knight."`
- **THEN** `Content` returned to callers is `"White develops the knight."`

#### Scenario: Unclosed think block consumes the reply
- **WHEN** a provider returns `"<think>long reasoning cut off at token limit"` without a closing tag
- **THEN** stripped `Content` is `""` so downstream empty-reply logging and fallback trigger cleanly

#### Scenario: LLM_MAX_TOKENS raises output budget
- **WHEN** `LLM_MAX_TOKENS` is set to `1024`
- **THEN** `Chat` uses `1024` as the output token budget across providers

### Requirement: Error and timeout propagation
HTTP error responses and context/request timeouts MUST return descriptive Go errors containing the HTTP status and response detail across `ollama`, `openai`, and `anthropic` modes so callers can log the exact cause and degrade cleanly to deterministic fallbacks.

#### Scenario: Upstream HTTP error
- **WHEN** any configured provider returns an HTTP 4xx or 5xx error body
- **THEN** `Chat` returns an error containing the HTTP status and response body excerpt

#### Scenario: Request exceeds LLM_TIMEOUT
- **WHEN** any configured provider fails to respond within `LLM_TIMEOUT` seconds
- **THEN** `Chat` aborts the request via `context.Context` and returns a timeout error
