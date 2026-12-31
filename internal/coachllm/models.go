package coachllm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	listModelsBodyLimit    = 1 << 20
	listModelsExcerptLimit = 512
	anthropicAPIVersion    = "2023-06-01"
)

// ListModels discovers provider models over HTTP. It uses ProductionHTTPClient
// so loopback requests bypass HTTP proxies. Config.Timeout is applied with
// context.WithTimeout. Ollama tries GET /v1/models and falls back to
// GET {origin}/api/tags. Discovery failures return [{LLM_MODEL}] when that
// value is set; otherwise they return an error.
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error) {
	if c == nil {
		return nil, fmt.Errorf("coachllm: list models: client is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if c.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.cfg.Timeout)
		defer cancel()
	}

	models, err := c.discoverModels(ctx)
	if err == nil {
		return models, nil
	}
	if isListModelsTimeout(ctx, err) {
		return nil, err
	}
	if model := strings.TrimSpace(c.cfg.Model); model != "" {
		return []ModelInfo{{Name: model, ID: model}}, nil
	}
	return nil, err
}

func (c *Client) discoverModels(ctx context.Context) ([]ModelInfo, error) {
	models, err := c.fetchAndParseModels(ctx, listModelsURL(c.cfg.BaseURL))
	if err == nil {
		return models, nil
	}
	if c.cfg.API != apiOllama || isListModelsTimeout(ctx, err) {
		return nil, err
	}

	fallback, fallbackErr := c.fetchAndParseModels(ctx, ollamaTagsURL(c.cfg.BaseURL))
	if fallbackErr == nil {
		return fallback, nil
	}
	if isListModelsTimeout(ctx, fallbackErr) {
		return nil, fallbackErr
	}
	return nil, fmt.Errorf("%w (ollama /api/tags fallback: %v)", err, fallbackErr)
}

func (c *Client) fetchAndParseModels(ctx context.Context, rawURL string) ([]ModelInfo, error) {
	body, err := c.getListModelsBody(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	models, err := parseModelsBody(body)
	if err != nil {
		return nil, fmt.Errorf("coachllm: list models: %w", err)
	}
	return models, nil
}

func (c *Client) getListModelsBody(ctx context.Context, rawURL string) ([]byte, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, fmt.Errorf("coachllm: list models: empty URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("coachllm: list models: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	c.applyListModelsAuth(req)

	resp, err := c.listModelsHTTPClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("coachllm: list models: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, listModelsBodyLimit))
	if err != nil {
		return nil, fmt.Errorf("coachllm: list models: read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("coachllm: list models: HTTP %d: %s", resp.StatusCode, excerptBody(body))
	}
	return body, nil
}

func (c *Client) listModelsHTTPClient() *http.Client {
	src := ProductionHTTPClient()
	if c != nil && c.httpClient != nil {
		src = c.httpClient
	}
	clone := *src
	if c != nil && c.cfg.Timeout > 0 {
		clone.Timeout = c.cfg.Timeout
	}
	return &clone
}

func (c *Client) applyListModelsAuth(req *http.Request) {
	if req == nil {
		return
	}
	switch c.cfg.API {
	case apiAnthropic:
		req.Header.Set("anthropic-version", anthropicAPIVersion)
		if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
			req.Header.Set("x-api-key", key)
		}
	default:
		if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
	}
}

func ollamaTagsURL(raw string) string {
	origin := stripV1Suffix(normalizeBaseURL(raw))
	if origin == "" {
		return ""
	}
	return origin + "/api/tags"
}

func parseModelsBody(body []byte) ([]ModelInfo, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode models JSON: %w", err)
	}

	if data, ok := raw["data"]; ok {
		return parseOpenAIModels(data)
	}
	if models, ok := raw["models"]; ok {
		return parseOllamaModels(models)
	}
	return nil, fmt.Errorf("models JSON missing data or models array")
}

func parseOpenAIModels(raw json.RawMessage) ([]ModelInfo, error) {
	var items []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decode OpenAI models: %w", err)
	}
	out := make([]ModelInfo, 0, len(items))
	for _, item := range items {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		out = append(out, ModelInfo{Name: id, ID: id})
	}
	return out, nil
}

func parseOllamaModels(raw json.RawMessage) ([]ModelInfo, error) {
	var items []struct {
		Name  string `json:"name"`
		Model string `json:"model"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decode Ollama models: %w", err)
	}
	out := make([]ModelInfo, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = strings.TrimSpace(item.Model)
		}
		if name == "" {
			continue
		}
		out = append(out, ModelInfo{Name: name, ID: name})
	}
	return out, nil
}

func excerptBody(body []byte) string {
	text := strings.TrimSpace(string(body))
	if text == "" {
		return "(empty body)"
	}
	if len(text) > listModelsExcerptLimit {
		return text[:listModelsExcerptLimit]
	}
	return text
}

func isListModelsTimeout(ctx context.Context, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	if ctx != nil && (errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled)) {
		return true
	}
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && timeout.Timeout()
}
