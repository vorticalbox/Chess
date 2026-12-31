package coachllm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestListModels_openai_successAndAuth(t *testing.T) {
	t.Parallel()

	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		writeJSON(w, map[string]any{
			"data": []map[string]string{
				{"id": "gpt-4o-mini"},
				{"id": "gpt-4o"},
			},
		})
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		APIKey:  "sk-test-openai",
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if gotPath != "/v1/models" {
		t.Fatalf("path = %q, want /v1/models", gotPath)
	}
	if gotAuth != "Bearer sk-test-openai" {
		t.Fatalf("Authorization = %q, want Bearer sk-test-openai", gotAuth)
	}
	assertModels(t, models, []ModelInfo{
		{Name: "gpt-4o-mini", ID: "gpt-4o-mini"},
		{Name: "gpt-4o", ID: "gpt-4o"},
	})
}

func TestListModels_anthropic_successAndAuth(t *testing.T) {
	t.Parallel()

	var gotKey, gotVersion, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		gotPath = r.URL.Path
		writeJSON(w, map[string]any{
			"data": []map[string]string{
				{"id": "claude-sonnet-4-6"},
			},
		})
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiAnthropic,
		BaseURL: srv.URL,
		APIKey:  "sk-ant-test",
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if gotPath != "/v1/models" {
		t.Fatalf("path = %q, want /v1/models", gotPath)
	}
	if gotKey != "sk-ant-test" {
		t.Fatalf("x-api-key = %q, want sk-ant-test", gotKey)
	}
	if gotVersion == "" {
		t.Fatal("anthropic-version header is empty")
	}
	assertModels(t, models, []ModelInfo{
		{Name: "claude-sonnet-4-6", ID: "claude-sonnet-4-6"},
	})
}

func TestListModels_openai_baseWithoutV1_hitsV1Models(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiOpenAI, "", "/v1/models")
}

func TestListModels_openai_baseWithV1_doesNotDoubleV1(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiOpenAI, "/v1", "/v1/models")
}

func TestListModels_anthropic_baseWithoutV1_hitsV1Models(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiAnthropic, "", "/v1/models")
}

func TestListModels_anthropic_baseWithV1_doesNotDoubleV1(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiAnthropic, "/v1", "/v1/models")
}

func TestListModels_ollama_baseWithoutV1_hitsV1Models(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiOllama, "", "/v1/models")
}

func TestListModels_ollama_baseWithV1_doesNotDoubleV1(t *testing.T) {
	t.Parallel()
	assertListModelsPath(t, apiOllama, "/v1", "/v1/models")
}

func TestListModels_ollama_fallsBackToApiTags(t *testing.T) {
	t.Parallel()

	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/v1/models":
			http.Error(w, "openai compatibility disabled", http.StatusNotFound)
		case "/api/tags":
			writeJSON(w, map[string]any{
				"models": []map[string]string{
					{"name": "qwen3:8b"},
					{"name": "llama3.2:latest"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOllama,
		BaseURL: srv.URL + "/v1",
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if len(paths) < 2 || paths[0] != "/v1/models" || paths[1] != "/api/tags" {
		t.Fatalf("paths = %v, want [/v1/models /api/tags]", paths)
	}
	assertModels(t, models, []ModelInfo{
		{Name: "qwen3:8b", ID: "qwen3:8b"},
		{Name: "llama3.2:latest", ID: "llama3.2:latest"},
	})
}

func TestListModels_fallbackToConfiguredModel(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "discovery unavailable", http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		Model:   "gpt-4o-mini",
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	assertModels(t, models, []ModelInfo{
		{Name: "gpt-4o-mini", ID: "gpt-4o-mini"},
	})
}

func TestListModels_contextTimeout(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() {
		close(release)
		srv.Close()
	})

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		Timeout: 50 * time.Millisecond,
	})

	_, err := client.ListModels(context.Background())
	if err == nil {
		t.Fatal("ListModels succeeded, want timeout error")
	}
	if !isListModelsTimeout(context.Background(), err) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ListModels error = %v, want timeout", err)
	}
}

func TestListModels_propagatesHTTPError(t *testing.T) {
	t.Parallel()

	const excerpt = "upstream exploded: quota exceeded"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, excerpt)
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     apiOpenAI,
		BaseURL: srv.URL,
		Timeout: 5 * time.Second,
	})

	_, err := client.ListModels(context.Background())
	if err == nil {
		t.Fatal("ListModels succeeded, want HTTP error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "503") {
		t.Fatalf("error %q missing status 503", msg)
	}
	if !strings.Contains(msg, excerpt) {
		t.Fatalf("error %q missing body excerpt %q", msg, excerpt)
	}
}

func TestListModels_loopbackBypassesHTTPProxy(t *testing.T) {
	var llmHits atomic.Int32
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llmHits.Add(1)
		if r.URL.Path != "/v1/models" {
			t.Errorf("LLM path = %q, want /v1/models", r.URL.Path)
		}
		writeJSON(w, map[string]any{
			"data": []map[string]string{{"id": "qwen3:8b"}},
		})
	}))
	t.Cleanup(llm.Close)

	var proxyHits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		http.Error(w, "proxy must not receive loopback ListModels", http.StatusBadGateway)
	}))
	t.Cleanup(proxy.Close)

	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("HTTPS_PROXY", proxy.URL)

	client := mustNewClient(t, Config{
		API:     apiOllama,
		BaseURL: llm.URL,
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	assertModels(t, models, []ModelInfo{{Name: "qwen3:8b", ID: "qwen3:8b"}})
	if llmHits.Load() == 0 {
		t.Fatal("loopback LLM server received zero ListModels requests")
	}
	if proxyHits.Load() != 0 {
		t.Fatalf("proxy received %d requests, want 0", proxyHits.Load())
	}
}

func assertListModelsPath(t *testing.T, api, baseSuffix, wantPath string) {
	t.Helper()

	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if strings.Contains(r.URL.Path, "/v1/v1") {
			t.Errorf("path %q doubled /v1", r.URL.Path)
		}
		writeJSON(w, map[string]any{
			"data": []map[string]string{{"id": "listed-model"}},
		})
	}))
	t.Cleanup(srv.Close)

	client := mustNewClient(t, Config{
		API:     api,
		BaseURL: srv.URL + baseSuffix,
		APIKey:  "test-key",
		Timeout: 5 * time.Second,
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if gotPath != wantPath {
		t.Fatalf("path = %q, want %q", gotPath, wantPath)
	}
	assertModels(t, models, []ModelInfo{{Name: "listed-model", ID: "listed-model"}})
}

func mustNewClient(t *testing.T, cfg Config) *Client {
	t.Helper()
	client, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func assertModels(t *testing.T, got, want []ModelInfo) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("models = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("models[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
}
