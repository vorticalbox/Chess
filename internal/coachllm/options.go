package coachllm

import "net/http"

// Option configures a Client constructed by New.
type Option func(*Client)

// WithHTTPClient overrides the HTTP client used by ListModels only.
// Chat ignores this option: Laravel Go v0.7.0 builds the AI registry with
// &http.Client{} and a nil Transport, so Chat uses the production
// DefaultTransport installed by New.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if c == nil || client == nil {
			return
		}
		c.httpClient = client
	}
}
