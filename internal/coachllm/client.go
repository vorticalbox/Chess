package coachllm

import "time"

// New validates cfg and returns a Client. Slice E attaches Chat, ListModels,
// DefaultModel, HTTP client options, and the production DefaultTransport install.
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
