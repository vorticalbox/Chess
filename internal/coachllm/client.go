package coachllm

import (
	"context"
	"strings"
	"time"
)

// New validates cfg, applies provider URL and timeout defaults, installs the
// loopback-aware Chat transport as http.DefaultTransport, and returns a Client.
// ListModels uses ProductionHTTPClient unless WithHTTPClient overrides it.
func New(cfg Config, opts ...Option) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL(cfg.API)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = time.Duration(defaultTimeout) * time.Second
	}

	InstallProductionDefaultTransport()

	client := &Client{cfg: cfg}
	for _, opt := range opts {
		if opt != nil {
			opt(client)
		}
	}
	return client, nil
}

// DefaultModel returns LLM_MODEL when set. When that value is blank, it
// discovers models once, caches the first name, and returns "" if discovery
// fails or yields no models.
func (c *Client) DefaultModel() string {
	if c == nil {
		return ""
	}
	if model := strings.TrimSpace(c.cfg.Model); model != "" {
		return model
	}

	c.defaultModelMu.Lock()
	defer c.defaultModelMu.Unlock()
	if c.defaultModelCached {
		return c.defaultModel
	}

	models, err := c.ListModels(context.Background())
	c.defaultModelCached = true
	if err != nil || len(models) == 0 {
		c.defaultModel = ""
		return ""
	}
	name := strings.TrimSpace(models[0].Name)
	if name == "" {
		name = strings.TrimSpace(models[0].ID)
	}
	c.defaultModel = name
	return name
}
