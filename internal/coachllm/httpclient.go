package coachllm

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var (
	productionOnce      sync.Once
	productionTransport http.RoundTripper
	productionClient    *http.Client
	chatTransport       *http.Transport

	installDefaultTransportOnce sync.Once
)

// ProductionHTTPClient returns the shared production client used by
// ListModels. Its Transport clones the process default, bypasses HTTP
// proxies for loopback hosts, and wraps the OpenAI reasoning RoundTripper.
func ProductionHTTPClient() *http.Client {
	ensureProductionHTTP()
	return productionClient
}

// InstallProductionDefaultTransport installs a loopback-aware
// *http.Transport as http.DefaultTransport once per process.
//
// Laravel Go v0.7.0 builds the AI registry with &http.Client{} and a nil
// Transport, so Chat uses http.DefaultTransport. The installed value must
// remain *http.Transport because Laravel clones DefaultTransport with a
// type assertion during boot. coachllm.New must call this so Chat inherits
// loopback proxy bypass.
//
// OpenAI reasoning body rewrite stays on ProductionHTTPClient. Chat itself
// omits max_tokens for reasoning models and sends max_completion_tokens
// through the SDK Option map, so the registry client does not need the
// RoundTripper wrapper.
func InstallProductionDefaultTransport() {
	installDefaultTransportOnce.Do(func() {
		ensureProductionHTTP()
		http.DefaultTransport = chatTransport
	})
}

func ensureProductionHTTP() {
	productionOnce.Do(func() {
		inner := cloneTransport(http.DefaultTransport)
		inner.Proxy = loopbackAwareProxy
		chatTransport = inner.Clone()
		chatTransport.Proxy = loopbackAwareProxy
		productionTransport = newOpenAIReasoningRoundTripper(inner)
		productionClient = &http.Client{Transport: productionTransport}
	})
}

func cloneTransport(rt http.RoundTripper) *http.Transport {
	if t, ok := rt.(*http.Transport); ok && t != nil {
		return t.Clone()
	}
	if t, ok := http.DefaultTransport.(*http.Transport); ok && t != nil {
		return t.Clone()
	}
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

// loopbackAwareProxy returns no proxy for 127.0.0.1, localhost, and ::1.
// Other hosts use http.ProxyFromEnvironment.
func loopbackAwareProxy(req *http.Request) (*url.URL, error) {
	return loopbackAwareProxyWith(req, http.ProxyFromEnvironment)
}

func loopbackAwareProxyWith(req *http.Request, envProxy func(*http.Request) (*url.URL, error)) (*url.URL, error) {
	if req != nil && req.URL != nil && isLoopbackHost(req.URL.Hostname()) {
		return nil, nil
	}
	if envProxy == nil {
		return http.ProxyFromEnvironment(req)
	}
	return envProxy(req)
}

func isLoopbackHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "127.0.0.1", "localhost", "::1":
		return true
	default:
		return false
	}
}
