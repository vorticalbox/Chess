package coachllm

import (
	"fmt"
	"time"

	"go.laravel.com/config"
)

const (
	apiOllama    = "ollama"
	apiOpenAI    = "openai"
	apiAnthropic = "anthropic"

	defaultAPI     = apiOllama
	defaultTimeout = 180

	defaultOllamaBaseURL    = "http://127.0.0.1:11434"
	defaultOpenAIBaseURL    = "https://api.openai.com"
	defaultAnthropicBaseURL = "https://api.anthropic.com"
)

// Config is the environment-driven CoachLLM configuration. Timeout is stored
// as a duration converted from LLM_TIMEOUT seconds. MaxTokens of 0 means
// LLM_MAX_TOKENS is unset.
type Config struct {
	API                     string
	BaseURL                 string
	APIKey                  string
	Model                   string
	Timeout                 time.Duration
	MaxTokens               int
	ReasoningModel          bool
	ReasoningEffort         string
	AnthropicThinkingBudget int
}

// ConfigFromEnv loads LLM_* variables through env.String, Int, Bool, and
// Lookup. Blank LLM_BASE_URL selects the provider default. Invalid LLM_API
// returns an error that names the unsupported value.
func ConfigFromEnv(env *config.Env) (Config, error) {
	if env == nil {
		return Config{}, fmt.Errorf("coachllm: config env is nil")
	}

	api := env.String("LLM_API", defaultAPI)
	baseURL, _ := env.Lookup("LLM_BASE_URL")
	apiKey := env.String("LLM_API_KEY")
	model := env.String("LLM_MODEL")
	timeoutSec := env.Int("LLM_TIMEOUT", defaultTimeout)
	maxTokens := env.Int("LLM_MAX_TOKENS", 0)
	reasoningModel := env.Bool("LLM_REASONING_MODEL", false)
	reasoningEffort := env.String("LLM_REASONING_EFFORT")
	thinkingBudget := env.Int("LLM_ANTHROPIC_THINKING_BUDGET", 0)

	if err := env.Err(); err != nil {
		return Config{}, err
	}

	cfg := Config{
		API:                     api,
		BaseURL:                 baseURL,
		APIKey:                  apiKey,
		Model:                   model,
		Timeout:                 time.Duration(timeoutSec) * time.Second,
		MaxTokens:               maxTokens,
		ReasoningModel:          reasoningModel,
		ReasoningEffort:         reasoningEffort,
		AnthropicThinkingBudget: thinkingBudget,
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL(cfg.API)
	}
	return cfg, nil
}

// Validate reports an unsupported API value. ConfigFromEnv and New both call
// it so a Config literal cannot skip the LLM_API check.
func (c Config) Validate() error {
	switch c.API {
	case apiOllama, apiOpenAI, apiAnthropic:
		return nil
	default:
		return fmt.Errorf("unsupported LLM_API %q (want ollama, openai, or anthropic)", c.API)
	}
}

// New validates cfg and returns a Client. Later slices attach Chat,
// ListModels, DefaultModel, and Option handling. Extra arguments are
// accepted so the constructor signature can grow without breaking callers.
func New(cfg Config, _ ...any) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL(cfg.API)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = time.Duration(defaultTimeout) * time.Second
	}
	return &Client{cfg: cfg}, nil
}

func defaultBaseURL(api string) string {
	switch api {
	case apiOpenAI:
		return defaultOpenAIBaseURL
	case apiAnthropic:
		return defaultAnthropicBaseURL
	default:
		return defaultOllamaBaseURL
	}
}
