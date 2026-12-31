package coachllm

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/aitest"

	"github.com/vorticalbox/chess/tests"
)

func TestDefaultModel_usesFirstListModel(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q, want /v1/models", r.URL.Path)
		}
		writeJSON(w, map[string]any{
			"data": []map[string]string{
				{"id": "first-discovered"},
				{"id": "second-discovered"},
			},
		})
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		APIKey:  "sk-test-openai",
		Timeout: 5 * time.Second,
	})

	if got := client.DefaultModel(); got != "first-discovered" {
		t.Fatalf("DefaultModel() = %q, want first-discovered", got)
	}
}

func TestDefaultModel_emptyWhenDiscoveryFails(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "discovery unavailable", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		Timeout: 5 * time.Second,
	})

	if got := client.DefaultModel(); got != "" {
		t.Fatalf("DefaultModel() = %q, want empty when discovery fails", got)
	}
}

func TestChat_aitest_PreventStrayPrompts(t *testing.T) {
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(aitest.Text("ok"))

	cfg := Config{
		API:     apiOllama,
		BaseURL: "http://127.0.0.1:11434",
		Model:   "qwen3:8b",
		Timeout: 180 * time.Second,
	}
	llm, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	res, err := llm.Chat(client.Context(), ChatRequest{
		Messages: []ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "ok" {
		t.Fatalf("Content = %q, want aitest SDK reply %q", res.Content, "ok")
	}
	fake.AssertPromptedCount(1)
}
