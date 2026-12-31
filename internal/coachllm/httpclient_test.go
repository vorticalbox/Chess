package coachllm

import (
	"net/http"
	"net/url"
	"testing"
)

func TestLoopbackAwareProxy_loopbackReturnsNil(t *testing.T) {
	t.Parallel()

	injected := func(*http.Request) (*url.URL, error) {
		return url.Parse("http://proxy.example:8080")
	}

	hosts := []string{
		"http://127.0.0.1:11434/v1/models",
		"http://127.0.0.1/v1/chat/completions",
		"http://localhost:1234/v1/models",
		"http://LOCALHOST:1234/v1/chat/completions",
		"http://[::1]:11434/v1/models",
		"http://[::1]/v1/chat/completions",
	}
	for _, raw := range hosts {
		req, err := http.NewRequest(http.MethodGet, raw, nil)
		if err != nil {
			t.Fatalf("NewRequest(%q): %v", raw, err)
		}
		got, err := loopbackAwareProxyWith(req, injected)
		if err != nil {
			t.Errorf("loopbackAwareProxyWith(%q): %v", raw, err)
			continue
		}
		if got != nil {
			t.Errorf("loopbackAwareProxyWith(%q) = %v, want nil", raw, got)
		}
	}
}

func TestLoopbackAwareProxy_nonLoopbackUsesEnvProxy(t *testing.T) {
	t.Parallel()

	want, err := url.Parse("http://proxy.example:8080")
	if err != nil {
		t.Fatal(err)
	}
	called := false
	injected := func(req *http.Request) (*url.URL, error) {
		called = true
		if req.URL.Hostname() != "api.openai.com" {
			t.Errorf("env proxy saw host %q, want api.openai.com", req.URL.Hostname())
		}
		return want, nil
	}

	req, err := http.NewRequest(http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := loopbackAwareProxyWith(req, injected)
	if err != nil {
		t.Fatalf("loopbackAwareProxyWith: %v", err)
	}
	if !called {
		t.Fatal("non-loopback request did not consult the env proxy lookup")
	}
	if got == nil || got.String() != want.String() {
		t.Fatalf("proxy = %v, want %v", got, want)
	}
}

func TestProductionHTTPClient_usesLoopbackAwareReasoningTransport(t *testing.T) {

	client := ProductionHTTPClient()
	if client == nil {
		t.Fatal("ProductionHTTPClient returned nil")
	}
	rt, ok := client.Transport.(*openaiReasoningRoundTripper)
	if !ok {
		t.Fatalf("Transport type %T, want *openaiReasoningRoundTripper", client.Transport)
	}
	inner, ok := rt.base.(*http.Transport)
	if !ok {
		t.Fatalf("inner transport type %T, want *http.Transport", rt.base)
	}
	if inner.Proxy == nil {
		t.Fatal("inner transport Proxy is nil")
	}

	loopback, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:11434/v1/models", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := inner.Proxy(loopback)
	if err != nil {
		t.Fatalf("production Proxy loopback: %v", err)
	}
	if got != nil {
		t.Fatalf("production Proxy loopback = %v, want nil", got)
	}
}

func TestInstallProductionDefaultTransport_wrapsOnceWithoutRecursion(t *testing.T) {
	orig := http.DefaultTransport
	t.Cleanup(func() {
		http.DefaultTransport = orig
	})

	InstallProductionDefaultTransport()
	first := http.DefaultTransport
	wrapped, ok := first.(*openaiReasoningRoundTripper)
	if !ok {
		t.Fatalf("DefaultTransport type %T, want *openaiReasoningRoundTripper", first)
	}
	if _, ok := wrapped.base.(*http.Transport); !ok {
		t.Fatalf("wrapped inner type %T, want cloned *http.Transport", wrapped.base)
	}

	InstallProductionDefaultTransport()
	if http.DefaultTransport != first {
		t.Fatal("second InstallProductionDefaultTransport replaced DefaultTransport")
	}
	again, ok := http.DefaultTransport.(*openaiReasoningRoundTripper)
	if !ok {
		t.Fatalf("DefaultTransport type %T after second install", http.DefaultTransport)
	}
	if _, nested := again.base.(*openaiReasoningRoundTripper); nested {
		t.Fatal("DefaultTransport wrap is recursive")
	}
}
