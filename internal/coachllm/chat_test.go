package coachllm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vorticalbox/chess/tests"
)

func TestChat_openai_authAndTimeout(t *testing.T) {
	var gotAuth, gotPath string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		mu.Unlock()
		writeOpenAIChat(w, "gpt-4o-mini", "ok")
	}))
	t.Cleanup(srv.Close)

	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "ok" {
		t.Fatalf("Content = %q, want ok", res.Content)
	}
	mu.Lock()
	auth, path := gotAuth, gotPath
	mu.Unlock()
	if auth != "Bearer sk-test-openai" {
		t.Fatalf("Authorization = %q, want Bearer sk-test-openai", auth)
	}
	if path != "/v1/chat/completions" {
		t.Fatalf("path = %q, want /v1/chat/completions", path)
	}

	assertChatTimesOut(t, apiOpenAI, "sk-test-openai", "gpt-4o-mini")
}

func TestChat_anthropic_authAndTimeout(t *testing.T) {
	var gotKey, gotVersion, gotPath string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		gotPath = r.URL.Path
		mu.Unlock()
		writeAnthropicChat(w, "claude-sonnet-4-6", "ok", "end_turn")
	}))
	t.Cleanup(srv.Close)

	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiAnthropic,
		BaseURL: srv.URL,
		APIKey:  "sk-ant-test",
		Model:   "claude-sonnet-4-6",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "ok" {
		t.Fatalf("Content = %q, want ok", res.Content)
	}
	mu.Lock()
	key, version, path := gotKey, gotVersion, gotPath
	mu.Unlock()
	if key != "sk-ant-test" {
		t.Fatalf("x-api-key = %q, want sk-ant-test", key)
	}
	if version == "" {
		t.Fatal("anthropic-version header is empty")
	}
	if path != "/v1/messages" {
		t.Fatalf("path = %q, want /v1/messages", path)
	}

	assertChatTimesOut(t, apiAnthropic, "sk-ant-test", "claude-sonnet-4-6")
}

func TestChat_openai_baseWithoutV1_hitsV1ChatCompletions(t *testing.T) {
	assertChatPath(t, apiOpenAI, "", "/v1/chat/completions")
}

func TestChat_openai_baseWithV1_doesNotDoubleV1(t *testing.T) {
	assertChatPath(t, apiOpenAI, "/v1", "/v1/chat/completions")
}

func TestChat_anthropic_baseWithoutV1_hitsV1Messages(t *testing.T) {
	assertChatPath(t, apiAnthropic, "", "/v1/messages")
}

func TestChat_anthropic_baseWithV1_doesNotDoubleV1(t *testing.T) {
	assertChatPath(t, apiAnthropic, "/v1", "/v1/messages")
}

func TestChat_ollama_baseWithoutV1_hitsV1ChatCompletions(t *testing.T) {
	assertChatPath(t, apiOllama, "", "/v1/chat/completions")
}

func TestChat_ollama_baseWithV1_doesNotDoubleV1(t *testing.T) {
	assertChatPath(t, apiOllama, "/v1", "/v1/chat/completions")
}

func TestChat_openai_standardBody(t *testing.T) {
	rec := startOpenAIChatServer(t, "gpt-4o-mini", "standard reply")
	ctx := tests.New(t).Context()
	temp := 0.2
	seed := 7
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: rec.server.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages:    []ChatMessage{{Role: "user", Content: "Hello"}},
		MaxTokens:   400,
		Temperature: &temp,
		Seed:        &seed,
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "standard reply" {
		t.Fatalf("Content = %q, want standard reply", res.Content)
	}

	body := rec.body(t)
	if rec.path() != "/v1/chat/completions" {
		t.Fatalf("path = %q, want /v1/chat/completions", rec.path())
	}
	assertJSONNumber(t, body, "temperature", 0.2)
	assertJSONNumber(t, body, "seed", 7)
	assertJSONNumber(t, body, "max_tokens", 400)
	assertNoThinkDisable(t, body)
}

func TestChat_defaultMaxTokens512(t *testing.T) {
	rec := startOpenAIChatServer(t, "gpt-4o-mini", "ok")
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: rec.server.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	if _, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	assertJSONNumber(t, rec.body(t), "max_tokens", 512)
}

func TestChat_openai_reasoningParams(t *testing.T) {
	cases := []struct {
		name           string
		model          string
		reasoningModel bool
	}{
		{name: "o3", model: "o3"},
		{name: "gpt-5", model: "gpt-5"},
		{name: "LLM_REASONING_MODEL", model: "custom-local-reasoner", reasoningModel: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := startOpenAIChatServer(t, tc.model, "reasoned")
			ctx := tests.New(t).Context()
			temp := 0.2
			llm := mustNewClient(t, Config{
				API:             apiOpenAI,
				BaseURL:         rec.server.URL,
				APIKey:          "sk-test-openai",
				Model:           tc.model,
				Timeout:         5 * time.Second,
				ReasoningModel:  tc.reasoningModel,
				ReasoningEffort: "medium",
			})

			if _, err := llm.Chat(ctx, ChatRequest{
				Model:       tc.model,
				Messages:    []ChatMessage{{Role: "user", Content: "Hello"}},
				MaxTokens:   400,
				Temperature: &temp,
			}); err != nil {
				t.Fatalf("Chat: %v", err)
			}

			body := rec.body(t)
			assertJSONNumber(t, body, "max_completion_tokens", 400)
			if body["reasoning_effort"] != "medium" {
				t.Fatalf("reasoning_effort = %#v, want medium", body["reasoning_effort"])
			}
			if _, ok := body["max_tokens"]; ok {
				t.Fatalf("max_tokens present on reasoning request: %#v", body["max_tokens"])
			}
			if _, ok := body["temperature"]; ok {
				t.Fatalf("temperature present on reasoning request: %#v", body["temperature"])
			}
		})
	}
}

func TestChat_openai_jsonSchema(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`)
	reply := `{"summary":"White develops the knight."}`
	rec := startOpenAIChatServer(t, "gpt-4o-mini", reply)
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: rec.server.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		System:     "You are a chess coach.",
		Messages:   []ChatMessage{{Role: "user", Content: "Summarize"}},
		JSONSchema: schema,
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != reply {
		t.Fatalf("Content = %q, want schema JSON %q", res.Content, reply)
	}

	body := rec.body(t)
	rf, ok := body["response_format"].(map[string]any)
	if !ok {
		t.Fatalf("response_format missing: %#v", body["response_format"])
	}
	if rf["type"] != "json_schema" {
		t.Fatalf("response_format.type = %#v, want json_schema", rf["type"])
	}
	js, ok := rf["json_schema"].(map[string]any)
	if !ok {
		t.Fatalf("response_format.json_schema missing: %#v", rf["json_schema"])
	}
	schemaOut, ok := js["schema"].(map[string]any)
	if !ok {
		t.Fatalf("json_schema.schema missing: %#v", js["schema"])
	}
	if schemaOut["type"] != "object" {
		t.Fatalf("schema.type = %#v, want object", schemaOut["type"])
	}
}

func TestChat_anthropic_standardSchema(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`)
	reply := `{"summary":"White develops the knight."}`
	rec := startAnthropicChatServer(t, "claude-sonnet-4-6", reply, "end_turn", nil)
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiAnthropic,
		BaseURL: rec.server.URL,
		APIKey:  "sk-ant-test",
		Model:   "claude-sonnet-4-6",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		System:     "You are a chess coach.",
		Messages:   []ChatMessage{{Role: "user", Content: "Summarize"}},
		JSONSchema: schema,
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if rec.path() != "/v1/messages" {
		t.Fatalf("path = %q, want /v1/messages", rec.path())
	}
	body := rec.body(t)
	if body["system"] != "You are a chess coach." {
		t.Fatalf("system = %#v, want top-level coach instruction", body["system"])
	}
	if res.Content != reply {
		t.Fatalf("Content = %q, want schema JSON %q", res.Content, reply)
	}
	assertAnthropicJSONSchema(t, body)
}

func TestChat_anthropic_thinkingBudget(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"]}`)
	reply := `{"summary":"Keep the king safe."}`
	thinking := []map[string]any{
		{"type": "thinking", "thinking": "internal scratch work"},
		{"type": "text", "text": reply},
	}
	rec := startAnthropicChatServer(t, "claude-sonnet-4-6", reply, "end_turn", thinking)
	ctx := tests.New(t).Context()
	temp := 0.2
	llm := mustNewClient(t, Config{
		API:                     apiAnthropic,
		BaseURL:                 rec.server.URL,
		APIKey:                  "sk-ant-test",
		Model:                   "claude-sonnet-4-6",
		Timeout:                 5 * time.Second,
		AnthropicThinkingBudget: 2048,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		System:      "You are a chess coach.",
		Messages:    []ChatMessage{{Role: "user", Content: "Plan"}},
		MaxTokens:   400,
		Temperature: &temp,
		JSONSchema:  schema,
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != reply {
		t.Fatalf("Content = %q, want thinking excluded and schema JSON kept", res.Content)
	}
	if strings.Contains(res.Content, "internal scratch work") {
		t.Fatal("Content included Anthropic thinking text")
	}

	body := rec.body(t)
	thinkingBody, ok := body["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking missing: %#v", body["thinking"])
	}
	if thinkingBody["type"] != "enabled" {
		t.Fatalf("thinking.type = %#v, want enabled", thinkingBody["type"])
	}
	assertJSONNumber(t, thinkingBody, "budget_tokens", 2048)
	if _, ok := body["temperature"]; ok {
		t.Fatalf("temperature present under extended thinking: %#v", body["temperature"])
	}
	maxTokens, ok := jsonFloat(body["max_tokens"])
	if !ok {
		t.Fatalf("max_tokens missing: %#v", body["max_tokens"])
	}
	if maxTokens < 2448 {
		t.Fatalf("max_tokens = %v, want >= 2448", maxTokens)
	}
	assertAnthropicJSONSchema(t, body)
	assertToolChoiceNotForced(t, body)
}

func TestChat_stripsThinkTags(t *testing.T) {
	rec := startOpenAIChatServer(t, "gpt-4o-mini", "<think>internal reasoning</think>\nWhite develops the knight.")
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: rec.server.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "White develops the knight." {
		t.Fatalf("Content = %q, want stripped reply", res.Content)
	}
}

func TestChat_respectsLLMMaxTokens(t *testing.T) {
	rec := startOpenAIChatServer(t, "gpt-4o-mini", "ok")
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:       apiOpenAI,
		BaseURL:   rec.server.URL,
		APIKey:    "sk-test-openai",
		Model:     "gpt-4o-mini",
		Timeout:   5 * time.Second,
		MaxTokens: 1024,
	})

	if _, err := llm.Chat(ctx, ChatRequest{
		Messages:  []ChatMessage{{Role: "user", Content: "Hello"}},
		MaxTokens: 400,
	}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	assertJSONNumber(t, rec.body(t), "max_tokens", 1024)
}

func TestChat_propagatesHTTPError(t *testing.T) {
	const excerpt = "upstream exploded: quota exceeded"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, excerpt)
	}))
	t.Cleanup(srv.Close)

	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	_, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err == nil {
		t.Fatal("Chat succeeded, want HTTP error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "503") {
		t.Fatalf("error %q missing status 503", msg)
	}
	if !strings.Contains(msg, excerpt) {
		t.Fatalf("error %q missing body excerpt %q", msg, excerpt)
	}
}

func TestChat_contextTimeout(t *testing.T) {
	assertChatTimesOut(t, apiOllama, "", "qwen3:8b")
}

func TestChat_mapsAnthropicLength(t *testing.T) {
	rec := startAnthropicChatServer(t, "claude-sonnet-4-6", "partial", "max_tokens", nil)
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiAnthropic,
		BaseURL: rec.server.URL,
		APIKey:  "sk-ant-test",
		Model:   "claude-sonnet-4-6",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.DoneReason != "length" {
		t.Fatalf("DoneReason = %q, want length", res.DoneReason)
	}
}

func TestChat_anthropic_excludesThinkingFromContent(t *testing.T) {
	content := []map[string]any{
		{"type": "thinking", "thinking": "hidden chain of thought"},
		{"type": "text", "text": "Play e4 and control the center."},
	}
	rec := startAnthropicChatServer(t, "claude-sonnet-4-6", "Play e4 and control the center.", "end_turn", content)
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiAnthropic,
		BaseURL: rec.server.URL,
		APIKey:  "sk-ant-test",
		Model:   "claude-sonnet-4-6",
		Timeout: 5 * time.Second,
	})

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "Play e4 and control the center." {
		t.Fatalf("Content = %q, want visible text only", res.Content)
	}
	if strings.Contains(res.Content, "hidden chain of thought") {
		t.Fatal("Content included Anthropic thinking block")
	}
}

func TestChat_ollama_neverDisablesThinking(t *testing.T) {
	rec := startOpenAIChatServer(t, "qwen3:8b", "ok")
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOllama,
		BaseURL: rec.server.URL,
		Model:   "qwen3:8b",
		Timeout: 5 * time.Second,
	})

	if _, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if rec.path() != "/v1/chat/completions" {
		t.Fatalf("path = %q, want /v1/chat/completions", rec.path())
	}
	assertNoThinkDisable(t, rec.body(t))
}

func TestChat_openai_authHeaderOnChat(t *testing.T) {
	var gotAuth string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		mu.Unlock()
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		writeOpenAIChat(w, "gpt-4o-mini", "ok")
	}))
	t.Cleanup(srv.Close)

	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		APIKey:  "sk-test-openai",
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	if _, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	mu.Lock()
	auth := gotAuth
	mu.Unlock()
	if auth != "Bearer sk-test-openai" {
		t.Fatalf("Authorization = %q, want Bearer sk-test-openai", auth)
	}
}

func TestChat_loopbackBypassesHTTPProxy(t *testing.T) {
	var llmHits atomic.Int32
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llmHits.Add(1)
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("LLM path = %q, want /v1/chat/completions", r.URL.Path)
		}
		writeOpenAIChat(w, "qwen3:8b", "loopback ok")
	}))
	t.Cleanup(llm.Close)

	var proxyHits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		http.Error(w, "proxy must not receive loopback Chat", http.StatusBadGateway)
	}))
	t.Cleanup(proxy.Close)

	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("HTTPS_PROXY", proxy.URL)

	ctx := tests.New(t).Context()
	client := mustNewClient(t, Config{
		API:     apiOllama,
		BaseURL: llm.URL,
		Model:   "qwen3:8b",
		Timeout: 5 * time.Second,
	})

	res, err := client.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if res.Content != "loopback ok" {
		t.Fatalf("Content = %q, want loopback ok", res.Content)
	}
	if llmHits.Load() == 0 {
		t.Fatal("loopback LLM server received zero Chat requests")
	}
	if proxyHits.Load() != 0 {
		t.Fatalf("proxy received %d requests, want 0", proxyHits.Load())
	}
}

type chatCapture struct {
	server  *httptest.Server
	mu      sync.Mutex
	gotPath string
	gotBody map[string]any
}

func (c *chatCapture) path() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gotPath
}

func (c *chatCapture) body(t *testing.T) map[string]any {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gotBody == nil {
		t.Fatal("chat server received no JSON body")
	}
	return c.gotBody
}

func startOpenAIChatServer(t *testing.T, model, content string) *chatCapture {
	t.Helper()
	rec := &chatCapture{}
	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := decodeJSONBody(t, r)
		rec.mu.Lock()
		rec.gotPath = r.URL.Path
		rec.gotBody = body
		rec.mu.Unlock()
		writeOpenAIChat(w, model, content)
	}))
	t.Cleanup(rec.server.Close)
	return rec
}

func startAnthropicChatServer(t *testing.T, model, content, stopReason string, blocks []map[string]any) *chatCapture {
	t.Helper()
	rec := &chatCapture{}
	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := decodeJSONBody(t, r)
		rec.mu.Lock()
		rec.gotPath = r.URL.Path
		rec.gotBody = body
		rec.mu.Unlock()
		if blocks != nil {
			writeAnthropicChatBlocks(w, model, stopReason, blocks)
			return
		}
		writeAnthropicChat(w, model, content, stopReason)
	}))
	t.Cleanup(rec.server.Close)
	return rec
}

func assertChatPath(t *testing.T, api, baseSuffix, wantPath string) {
	t.Helper()

	var gotPath string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotPath = r.URL.Path
		mu.Unlock()
		if strings.Contains(r.URL.Path, "/v1/v1") {
			t.Errorf("path %q doubled /v1", r.URL.Path)
		}
		switch api {
		case apiAnthropic:
			writeAnthropicChat(w, "test-model", "ok", "end_turn")
		default:
			writeOpenAIChat(w, "test-model", "ok")
		}
	}))
	t.Cleanup(srv.Close)

	cfg := Config{
		API:     api,
		BaseURL: srv.URL + baseSuffix,
		APIKey:  "test-key",
		Model:   "test-model",
		Timeout: 5 * time.Second,
	}
	ctx := tests.New(t).Context()
	llm := mustNewClient(t, cfg)
	if _, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	mu.Lock()
	path := gotPath
	mu.Unlock()
	if path != wantPath {
		t.Fatalf("path = %q, want %q", path, wantPath)
	}
}

func assertChatTimesOut(t *testing.T, api, apiKey, model string) {
	t.Helper()

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() {
		close(release)
		srv.Close()
	})

	ctx := tests.New(t).Context()
	llm := mustNewClient(t, Config{
		API:     api,
		BaseURL: srv.URL,
		APIKey:  apiKey,
		Model:   model,
		Timeout: 80 * time.Millisecond,
	})

	start := time.Now()
	_, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("Chat succeeded, want timeout error")
	}
	if elapsed > 3*time.Second {
		t.Fatalf("Chat timeout took %s, want abort near LLM_TIMEOUT", elapsed)
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "timeout") && !strings.Contains(msg, "deadline") && !strings.Contains(msg, "canceled") && !strings.Contains(msg, "cancelled") {
		t.Fatalf("Chat error = %v, want timeout", err)
	}
}

func writeOpenAIChat(w http.ResponseWriter, model, content string) {
	writeJSON(w, map[string]any{
		"id":    "chatcmpl-test",
		"model": model,
		"choices": []map[string]any{{
			"index": 0,
			"message": map[string]any{
				"role":    "assistant",
				"content": content,
			},
			"finish_reason": "stop",
		}},
		"usage": map[string]any{
			"prompt_tokens":     3,
			"completion_tokens": 4,
		},
	})
}

func writeAnthropicChat(w http.ResponseWriter, model, content, stopReason string) {
	writeAnthropicChatBlocks(w, model, stopReason, []map[string]any{
		{"type": "text", "text": content},
	})
}

func writeAnthropicChatBlocks(w http.ResponseWriter, model, stopReason string, blocks []map[string]any) {
	writeJSON(w, map[string]any{
		"id":          "msg_test",
		"type":        "message",
		"role":        "assistant",
		"model":       model,
		"content":     blocks,
		"stop_reason": stopReason,
		"usage": map[string]any{
			"input_tokens":  11,
			"output_tokens": 7,
		},
	})
}

func decodeJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Errorf("read body: %v", err)
		return nil
	}
	if len(raw) == 0 {
		return map[string]any{}
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Errorf("decode body: %v", err)
		return nil
	}
	return body
}

func assertJSONNumber(t *testing.T, body map[string]any, key string, want float64) {
	t.Helper()
	got, ok := jsonFloat(body[key])
	if !ok {
		t.Fatalf("%s missing or not a number: %#v", key, body[key])
	}
	if got != want {
		t.Fatalf("%s = %v, want %v", key, got, want)
	}
}

func jsonFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func assertNoThinkDisable(t *testing.T, body map[string]any) {
	t.Helper()
	if v, ok := body["think"]; ok {
		t.Fatalf("outbound body included think: %#v", v)
	}
}

func assertAnthropicJSONSchema(t *testing.T, body map[string]any) {
	t.Helper()
	oc, ok := body["output_config"].(map[string]any)
	if !ok {
		t.Fatalf("output_config missing: %#v", body["output_config"])
	}
	format, ok := oc["format"].(map[string]any)
	if !ok {
		t.Fatalf("output_config.format missing: %#v", oc["format"])
	}
	if format["type"] != "json_schema" {
		t.Fatalf("output_config.format.type = %#v, want json_schema", format["type"])
	}
}

func assertToolChoiceNotForced(t *testing.T, body map[string]any) {
	t.Helper()
	choice, ok := body["tool_choice"]
	if !ok || choice == nil {
		return
	}
	switch v := choice.(type) {
	case string:
		if v == "any" || v == "required" {
			t.Fatalf("tool_choice forced: %#v", choice)
		}
	case map[string]any:
		typ, _ := v["type"].(string)
		if typ == "any" || typ == "tool" || typ == "required" {
			t.Fatalf("tool_choice forced: %#v", choice)
		}
	default:
		t.Fatalf("unexpected tool_choice: %#v", choice)
	}
}
