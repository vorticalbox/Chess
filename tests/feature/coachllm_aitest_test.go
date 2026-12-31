package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/aitest"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/tests"
)

func TestChat_aitest_PreventStrayPrompts(t *testing.T) {
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(aitest.Text("ok"))

	llm, err := coachllm.New(coachllm.Config{
		API:     "ollama",
		BaseURL: "http://127.0.0.1:11434",
		Model:   "qwen3:8b",
		Timeout: 180 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := llm.Chat(client.Context(), coachllm.ChatRequest{
		Messages: []coachllm.ChatMessage{{Role: "user", Content: "Hello"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "ok" {
		t.Fatalf("Content = %q, want aitest SDK reply %q", res.Content, "ok")
	}
	fake.AssertPromptedCount(1)
}
