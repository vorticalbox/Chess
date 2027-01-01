package coachllm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/ai"
)

const defaultCallerMaxTokens = 512

// Chat runs one non-streaming completion through go.laravel.com/ai.
// Production callers pass a Laravel request context so ai.From(ctx) can
// resolve the application registry. Chat never streams tokens.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if c == nil {
		return ChatResponse{}, fmt.Errorf("coachllm: chat: client is nil")
	}
	if ctx == nil {
		return ChatResponse{}, fmt.Errorf("coachllm: chat: context is nil")
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.DefaultModel()
	}
	if model == "" {
		return ChatResponse{}, fmt.Errorf("coachllm: no LLM model configured")
	}

	timeout := c.cfg.Timeout
	if timeout <= 0 {
		timeout = time.Duration(defaultTimeout) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	budget := outputTokenBudget(req, c.cfg)
	maxTokens := budget
	openaiReasoning := c.cfg.API == apiOpenAI && IsOpenAIReasoningModel(model, c.cfg)
	anthropicThinking := c.cfg.API == apiAnthropic && c.cfg.AnthropicThinkingBudget > 0
	if anthropicThinking {
		need := c.cfg.AnthropicThinkingBudget + budget
		if maxTokens < need {
			maxTokens = need
		}
	}
	if openaiReasoning {
		ctx = WithOpenAIReasoning(ctx)
	}

	target, err := c.providerTarget()
	if err != nil {
		return ChatResponse{}, err
	}

	prompt, history := splitChatMessages(req.Messages)
	pending := ai.Prompt(prompt).
		Instructions(req.System).
		Provider(target).
		Model(ai.ModelID(model)).
		Timeout(timeout)
	// OpenAI-compatible buildBody writes max_tokens whenever MaxOutputTokens
	// is set. Reasoning models must send max_completion_tokens instead, so
	// the budget is applied through Option below rather than MaxOutputTokens.
	if !openaiReasoning {
		pending = pending.MaxOutputTokens(maxTokens)
	}
	if len(history) > 0 {
		pending = pending.Messages(history...)
	}

	if !openaiReasoning && !anthropicThinking && req.Temperature != nil {
		pending = pending.Temperature(*req.Temperature)
	}
	if req.Seed != nil {
		pending = pending.Seed(int64(*req.Seed))
	}

	pending = applyProviderOptions(pending, c.cfg, budget, openaiReasoning, anthropicThinking)

	pending, err = attachChatTools(pending, req.Tools, anthropicThinking)
	if err != nil {
		return ChatResponse{}, err
	}

	if len(req.JSONSchema) > 0 {
		schema, err := parseJSONSchema(req.JSONSchema)
		if err != nil {
			return ChatResponse{}, err
		}
		ctx = withJSONSchema(ctx, schema)
		if _, ok := jsonSchemaFromContext(ctx); !ok {
			return ChatResponse{}, fmt.Errorf("coachllm: JSON schema missing from context")
		}
		release := publishJSONSchema(schema)
		structured := pending.Output[dynamicJSONSchema]()
		release()
		res, err := structured.Run(ctx)
		if err != nil {
			return ChatResponse{}, wrapChatError(err)
		}
		return normalizeChatResponse(res.Text, res.Usage, res.FinishReason, res.ToolCalls), nil
	}

	res, err := pending.Run(ctx)
	if err != nil {
		return ChatResponse{}, wrapChatError(err)
	}
	return normalizeChatResponse(res.Text, res.Usage, res.FinishReason, res.ToolCalls), nil
}

func attachChatTools(pending ai.Pending[string], defs []ToolDef, anthropicThinking bool) (ai.Pending[string], error) {
	if len(defs) == 0 {
		return pending, nil
	}
	tools, err := coachClientTools(defs)
	if err != nil {
		return pending, err
	}
	pending = pending.Tools(tools...)
	if anthropicThinking {
		pending = pending.ToolChoice(ai.ToolChoiceAuto)
	}
	return pending, nil
}

func coachClientTools(defs []ToolDef) ([]ai.Tool, error) {
	tools := make([]ai.Tool, 0, len(defs))
	for _, def := range defs {
		name := strings.TrimSpace(def.Name)
		if name == "" {
			return nil, fmt.Errorf("coachllm: tool name is empty")
		}
		schema, err := parseToolParameters(name, def.Parameters)
		if err != nil {
			return nil, err
		}
		tools = append(tools, ai.Client(name, strings.TrimSpace(def.Description), schema))
	}
	return tools, nil
}

func parseToolParameters(toolName string, raw json.RawMessage) (ai.Schema, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ai.NoInput, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ai.Schema{}, fmt.Errorf("coachllm: tool %q parameters: %w", toolName, err)
	}
	return ai.Schema{Name: toolName, Raw: decoded}, nil
}

func applyProviderOptions(pending ai.Pending[string], cfg Config, budget int, openaiReasoning, anthropicThinking bool) ai.Pending[string] {
	if openaiReasoning {
		opts := map[string]any{
			"max_completion_tokens": budget,
		}
		if effort := ReasoningEffort(cfg); effort != "" {
			opts["reasoning_effort"] = effort
		}
		pending = pending.Option("openai-compatible", opts)
	}
	if anthropicThinking {
		pending = pending.Option("anthropic", map[string]any{
			"thinking": map[string]any{
				"type":          "enabled",
				"budget_tokens": cfg.AnthropicThinkingBudget,
			},
		})
	}
	return pending
}

func outputTokenBudget(req ChatRequest, cfg Config) int {
	budget := req.MaxTokens
	if budget <= 0 {
		budget = defaultCallerMaxTokens
	}
	if cfg.MaxTokens > 0 {
		budget = cfg.MaxTokens
	}
	return budget
}

func splitChatMessages(messages []ChatMessage) (string, []ai.Message) {
	lastUser := -1
	for i, msg := range messages {
		if strings.EqualFold(strings.TrimSpace(msg.Role), "user") {
			lastUser = i
		}
	}

	prompt := ""
	historyEnd := len(messages)
	if lastUser >= 0 {
		prompt = messages[lastUser].Content
		historyEnd = lastUser
	}

	history := make([]ai.Message, 0, historyEnd)
	for _, msg := range messages[:historyEnd] {
		switch strings.ToLower(strings.TrimSpace(msg.Role)) {
		case "assistant":
			history = append(history, ai.AssistantMessage(msg.Content))
		case "system":
			history = append(history, ai.SystemMessage(msg.Content))
		default:
			history = append(history, ai.UserMessage(msg.Content))
		}
	}
	return prompt, history
}

func normalizeChatResponse(text string, usage ai.Usage, finish ai.FinishReason, calls []ai.ToolCall) ChatResponse {
	out := ChatResponse{
		Content:         StripThinking(text),
		EvalCount:       int(usage.OutputTokens),
		PromptEvalCount: int(usage.InputTokens),
		DoneReason:      normalizeDoneReason(finish),
	}
	if len(calls) > 0 {
		out.ToolCalls = make([]ToolCall, 0, len(calls))
		for _, call := range calls {
			args := json.RawMessage(call.Arguments)
			if len(args) == 0 {
				args = json.RawMessage("{}")
			}
			out.ToolCalls = append(out.ToolCalls, ToolCall{
				ID:        call.ID,
				Name:      call.Name,
				Arguments: args,
			})
		}
	}
	return out
}

func normalizeDoneReason(finish ai.FinishReason) string {
	switch finish {
	case ai.FinishLength:
		return "length"
	case "":
		return ""
	default:
		reason := string(finish)
		if reason == "max_tokens" {
			return "length"
		}
		return reason
	}
}

func wrapChatError(err error) error {
	if err == nil {
		return nil
	}

	var providerErr *ai.ProviderError
	if errors.As(err, &providerErr) && providerErr.Status > 0 {
		return fmt.Errorf("coachllm: chat: HTTP %d: %s", providerErr.Status, chatErrorExcerpt(providerErr.Message))
	}

	var rateLimited *ai.RateLimitedError
	if errors.As(err, &rateLimited) {
		return fmt.Errorf("coachllm: chat: HTTP 429: %s", chatErrorExcerpt(rateLimited.Message))
	}

	var overloaded *ai.OverloadedError
	if errors.As(err, &overloaded) {
		status := overloaded.Status
		if status == 0 {
			status = 529
		}
		return fmt.Errorf("coachllm: chat: HTTP %d: %s", status, chatErrorExcerpt(overloaded.Message))
	}

	var credits *ai.InsufficientCreditsError
	if errors.As(err, &credits) {
		return fmt.Errorf("coachllm: chat: HTTP 402: %s", chatErrorExcerpt(credits.Message))
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, ai.ErrCancelled) {
		return fmt.Errorf("coachllm: chat: timeout: %w", err)
	}
	return fmt.Errorf("coachllm: chat: %w", err)
}

func chatErrorExcerpt(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return "(empty body)"
	}
	if len(msg) > 512 {
		return msg[:512]
	}
	return msg
}
