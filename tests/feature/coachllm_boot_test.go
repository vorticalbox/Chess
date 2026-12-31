package feature_test

import (
	"testing"
	"time"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/tests"
)

func TestLaravelBootAfterCoachLLMNew(t *testing.T) {
	_, err := coachllm.New(coachllm.Config{
		API:     "ollama",
		Model:   "qwen3:8b",
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_ = tests.New(t).Context()
}
