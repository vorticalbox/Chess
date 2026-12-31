package coachllm

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
)

func TestConfigFromEnv_defaults(t *testing.T) {
	t.Parallel()

	cfg, err := ConfigFromEnv(config.NewEnv(nil))
	if err != nil {
		t.Fatalf("ConfigFromEnv defaults: %v", err)
	}
	if cfg.API != "ollama" {
		t.Fatalf("API = %q, want ollama", cfg.API)
	}
	if cfg.BaseURL != "http://127.0.0.1:11434" {
		t.Fatalf("BaseURL = %q, want http://127.0.0.1:11434", cfg.BaseURL)
	}
	if cfg.Timeout != 180*time.Second {
		t.Fatalf("Timeout = %s, want 180s", cfg.Timeout)
	}
	if cfg.APIKey != "" {
		t.Fatalf("APIKey = %q, want empty", cfg.APIKey)
	}
	if cfg.Model != "" {
		t.Fatalf("Model = %q, want empty", cfg.Model)
	}
	if cfg.MaxTokens != 0 {
		t.Fatalf("MaxTokens = %d, want 0", cfg.MaxTokens)
	}
	if cfg.ReasoningModel {
		t.Fatal("ReasoningModel = true, want false")
	}
	if cfg.ReasoningEffort != "" {
		t.Fatalf("ReasoningEffort = %q, want empty", cfg.ReasoningEffort)
	}
	if cfg.AnthropicThinkingBudget != 0 {
		t.Fatalf("AnthropicThinkingBudget = %d, want 0", cfg.AnthropicThinkingBudget)
	}
}

func TestConfigFromEnv_openaiDefaultBaseURL(t *testing.T) {
	t.Parallel()

	cfg, err := ConfigFromEnv(config.NewEnv(map[string]string{
		"LLM_API": "openai",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv openai default base: %v", err)
	}
	if cfg.API != "openai" {
		t.Fatalf("API = %q, want openai", cfg.API)
	}
	if cfg.BaseURL != "https://api.openai.com" {
		t.Fatalf("BaseURL = %q, want https://api.openai.com", cfg.BaseURL)
	}
	if cfg.Timeout != 180*time.Second {
		t.Fatalf("Timeout = %s, want 180s", cfg.Timeout)
	}
}

func TestConfigFromEnv_anthropicDefaultBaseURL(t *testing.T) {
	t.Parallel()

	cfg, err := ConfigFromEnv(config.NewEnv(map[string]string{
		"LLM_API": "anthropic",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv anthropic default base: %v", err)
	}
	if cfg.API != "anthropic" {
		t.Fatalf("API = %q, want anthropic", cfg.API)
	}
	if cfg.BaseURL != "https://api.anthropic.com" {
		t.Fatalf("BaseURL = %q, want https://api.anthropic.com", cfg.BaseURL)
	}
	if cfg.Timeout != 180*time.Second {
		t.Fatalf("Timeout = %s, want 180s", cfg.Timeout)
	}
}

func TestConfigFromEnv_invalidAPI(t *testing.T) {
	t.Parallel()

	_, err := ConfigFromEnv(config.NewEnv(map[string]string{
		"LLM_API": "gemini",
	}))
	if err == nil {
		t.Fatal("ConfigFromEnv invalid API: got nil error")
	}
	if !strings.Contains(err.Error(), "gemini") {
		t.Fatalf("ConfigFromEnv invalid API error = %q, want it to name gemini", err)
	}
}

func TestNew_invalidAPI(t *testing.T) {
	t.Parallel()

	_, err := New(Config{API: "gemini"})
	if err == nil {
		t.Fatal("New invalid API: got nil error")
	}
	if !strings.Contains(err.Error(), "gemini") {
		t.Fatalf("New invalid API error = %q, want it to name gemini", err)
	}
}

func TestConfigFromEnv_customBaseURLKeyAndTimeout(t *testing.T) {
	t.Parallel()

	cfg, err := ConfigFromEnv(config.NewEnv(map[string]string{
		"LLM_API":                       "openai",
		"LLM_BASE_URL":                  "http://127.0.0.1:1234/v1",
		"LLM_API_KEY":                   "sk-test-openai",
		"LLM_MODEL":                     "gpt-4o-mini",
		"LLM_TIMEOUT":                   "30",
		"LLM_MAX_TOKENS":                "1024",
		"LLM_REASONING_MODEL":           "1",
		"LLM_REASONING_EFFORT":          "medium",
		"LLM_ANTHROPIC_THINKING_BUDGET": "2048",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv custom openai: %v", err)
	}
	if cfg.API != "openai" {
		t.Fatalf("API = %q, want openai", cfg.API)
	}
	if cfg.BaseURL != "http://127.0.0.1:1234/v1" {
		t.Fatalf("BaseURL = %q, want custom openai base", cfg.BaseURL)
	}
	if cfg.APIKey != "sk-test-openai" {
		t.Fatalf("APIKey = %q, want sk-test-openai", cfg.APIKey)
	}
	if cfg.Model != "gpt-4o-mini" {
		t.Fatalf("Model = %q, want gpt-4o-mini", cfg.Model)
	}
	if cfg.Timeout != 30*time.Second {
		t.Fatalf("Timeout = %s, want 30s", cfg.Timeout)
	}
	if cfg.MaxTokens != 1024 {
		t.Fatalf("MaxTokens = %d, want 1024", cfg.MaxTokens)
	}
	if !cfg.ReasoningModel {
		t.Fatal("ReasoningModel = false, want true")
	}
	if cfg.ReasoningEffort != "medium" {
		t.Fatalf("ReasoningEffort = %q, want medium", cfg.ReasoningEffort)
	}
	if cfg.AnthropicThinkingBudget != 2048 {
		t.Fatalf("AnthropicThinkingBudget = %d, want 2048", cfg.AnthropicThinkingBudget)
	}

	cfg, err = ConfigFromEnv(config.NewEnv(map[string]string{
		"LLM_API":      "anthropic",
		"LLM_BASE_URL": "https://anthropic.example/v1",
		"LLM_API_KEY":  "sk-ant-test",
		"LLM_TIMEOUT":  "45",
	}))
	if err != nil {
		t.Fatalf("ConfigFromEnv custom anthropic: %v", err)
	}
	if cfg.API != "anthropic" {
		t.Fatalf("API = %q, want anthropic", cfg.API)
	}
	if cfg.BaseURL != "https://anthropic.example/v1" {
		t.Fatalf("BaseURL = %q, want custom anthropic base", cfg.BaseURL)
	}
	if cfg.APIKey != "sk-ant-test" {
		t.Fatalf("APIKey = %q, want sk-ant-test", cfg.APIKey)
	}
	if cfg.Timeout != 45*time.Second {
		t.Fatalf("Timeout = %s, want 45s", cfg.Timeout)
	}
}
