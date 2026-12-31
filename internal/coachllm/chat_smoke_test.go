package coachllm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vorticalbox/chess/tests"
)

func TestChat_smoke_ollamaHitsSDKPath(t *testing.T) {
	var gotPath, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		if model, ok := payload["model"].(string); ok {
			gotModel = model
		}
		if _, hasThink := payload["think"]; hasThink {
			t.Errorf("outbound body included think: %#v", payload["think"])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":    "chatcmpl-smoke",
			"model": "qwen3:8b",
			"choices": []map[string]any{{
				"index": 0,
				"message": map[string]any{
					"role":    "assistant",
					"content": "<think>hidden</think>\nHello from fake",
				},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{
				"prompt_tokens":     3,
				"completion_tokens": 4,
			},
		})
	}))
	t.Cleanup(srv.Close)

	ctx := tests.New(t).Context()

	llm, err := New(Config{
		API:     apiOllama,
		BaseURL: srv.URL,
		Model:   "qwen3:8b",
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := llm.Chat(ctx, ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if gotPath != "/v1/chat/completions" {
		t.Fatalf("path = %q, want /v1/chat/completions", gotPath)
	}
	if gotModel != "qwen3:8b" {
		t.Fatalf("model = %q, want qwen3:8b", gotModel)
	}
	if res.Content != "Hello from fake" {
		t.Fatalf("Content = %q, want stripped fake reply", res.Content)
	}
	if res.PromptEvalCount != 3 || res.EvalCount != 4 {
		t.Fatalf("usage = prompt %d eval %d, want 3 and 4", res.PromptEvalCount, res.EvalCount)
	}
}

func TestLaravelBootAfterCoachLLMNew(t *testing.T) {
	_, err := New(Config{API: apiOllama, Model: "qwen3:8b", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_ = tests.New(t).Context()
}
