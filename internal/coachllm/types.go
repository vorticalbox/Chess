package coachllm

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
)

// CoachLLM is the provider-agnostic coaching transport. Chat and ListModels
// honor Config.Timeout. DefaultModel returns LLM_MODEL when set, otherwise
// the first discovered model, or empty when discovery fails.
type CoachLLM interface {
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
	ListModels(ctx context.Context) ([]ModelInfo, error)
	DefaultModel() string
}

// ChatRequest is one non-streaming completion. Empty Model means
// DefaultModel(). MaxTokens of 0 means the caller default 512 unless
// LLM_MAX_TOKENS overrides it. Tools stay empty until Phase 8.
type ChatRequest struct {
	Model       string
	System      string
	Messages    []ChatMessage
	MaxTokens   int
	Temperature *float64
	Seed        *int
	JSONSchema  json.RawMessage
	Tools       []ToolDef
}

// ChatMessage is one prior turn. Role is "user" or "assistant".
type ChatMessage struct {
	Role    string
	Content string
}

// ChatResponse is the normalized provider reply after thinking-block cleanup.
// DoneReason is "length" when the output budget truncated the reply.
type ChatResponse struct {
	Content         string
	EvalCount       int
	PromptEvalCount int
	DoneReason      string
	ToolCalls       []ToolCall
}

// ToolDef is a deterministic visual UI tool offered to the model.
type ToolDef struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

// ToolCall is one model-requested tool invocation. Later phases validate
// arguments before any UI action runs.
type ToolCall struct {
	ID        string
	Name      string
	Arguments json.RawMessage
}

// ModelInfo is one discovered or fallback model. Name and ID are typically
// the same provider model identifier.
type ModelInfo struct {
	Name string
	ID   string
}

// FallbackResult is the coaching payload contract: fallback true plus a
// concise fallback_reason whenever a deterministic template is returned.
type FallbackResult struct {
	Fallback       bool   `json:"fallback"`
	FallbackReason string `json:"fallback_reason"`
}

// Client is the CoachLLM implementation. Chat uses the Laravel Go AI SDK
// through the loopback-aware DefaultTransport installed by New. ListModels uses
// ProductionHTTPClient unless WithHTTPClient overrides that client.
type Client struct {
	cfg Config

	// httpClient overrides ListModels only. Chat never reads this field.
	httpClient *http.Client

	defaultModelMu     sync.Mutex
	defaultModelCached bool
	defaultModel       string
}
