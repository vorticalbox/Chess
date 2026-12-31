package coachllm

import (
	"fmt"

	"go.laravel.com/ai"
)

// providerTarget builds the Laravel Go runtime provider for cfg.API.
//
// openai uses OpenAICompatible, not ai.OpenAI: the built-in OpenAI driver
// posts /v1/responses, while the spec requires Chat Completions
// /v1/chat/completions. The OpenAI-compatible target name is
// "openai-compatible", which is also the Option map key Chat must use.
func (c *Client) providerTarget() (ai.ProviderTarget, error) {
	if c == nil {
		return ai.ProviderTarget{}, fmt.Errorf("coachllm: provider: client is nil")
	}
	switch c.cfg.API {
	case apiOllama:
		return ai.Ollama(chatCompletionsBaseURL(c.cfg.BaseURL)), nil
	case apiOpenAI:
		return ai.OpenAICompatible(chatCompletionsBaseURL(c.cfg.BaseURL), c.cfg.APIKey), nil
	case apiAnthropic:
		return ai.Anthropic(c.cfg.APIKey).BaseURL(anthropicOriginURL(c.cfg.BaseURL)), nil
	default:
		return ai.ProviderTarget{}, fmt.Errorf("unsupported LLM_API %q (want ollama, openai, or anthropic)", c.cfg.API)
	}
}
