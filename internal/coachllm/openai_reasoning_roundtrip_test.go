package coachllm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestReasoningRoundTripper_rewritesChatCompletions(t *testing.T) {

	var got map[string]any
	var gotLen int64
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotLen = r.ContentLength
		gotHeader = r.Header.Get("Content-Length")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if int64(len(body)) != r.ContentLength {
			t.Errorf("ContentLength = %d, body len = %d", r.ContentLength, len(body))
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: newOpenAIReasoningRoundTripper(cloneTransport(http.DefaultTransport))}
	payload := map[string]any{
		"model":            "o3",
		"max_tokens":       400,
		"temperature":      0.2,
		"reasoning_effort": "medium",
		"messages":         []any{map[string]any{"role": "user", "content": "hi"}},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(raw))

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}

	if _, ok := got["max_tokens"]; ok {
		t.Errorf("max_tokens still present: %v", got["max_tokens"])
	}
	if _, ok := got["temperature"]; ok {
		t.Errorf("temperature still present: %v", got["temperature"])
	}
	if got["max_completion_tokens"] != float64(400) {
		t.Errorf("max_completion_tokens = %v, want 400", got["max_completion_tokens"])
	}
	if got["reasoning_effort"] != "medium" {
		t.Errorf("reasoning_effort = %v, want medium", got["reasoning_effort"])
	}
	if got["model"] != "o3" {
		t.Errorf("model = %v, want o3", got["model"])
	}
	if gotLen <= 0 {
		t.Errorf("ContentLength = %d, want rewritten body length", gotLen)
	}
	if gotHeader != strconv.FormatInt(gotLen, 10) {
		t.Errorf("Content-Length header = %q, want %d", gotHeader, gotLen)
	}
}

func TestReasoningRoundTripper_contextMarksCustomModel(t *testing.T) {

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: newOpenAIReasoningRoundTripper(cloneTransport(http.DefaultTransport))}
	raw := []byte(`{"model":"custom-reasoner","max_tokens":128,"temperature":0.7}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(WithOpenAIReasoning(context.Background()))

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer res.Body.Close()

	if _, ok := got["max_tokens"]; ok {
		t.Errorf("max_tokens still present: %v", got)
	}
	if _, ok := got["temperature"]; ok {
		t.Errorf("temperature still present: %v", got)
	}
	if got["max_completion_tokens"] != float64(128) {
		t.Errorf("max_completion_tokens = %v, want 128", got["max_completion_tokens"])
	}
}

func TestReasoningRoundTripper_leavesStandardRequestsAlone(t *testing.T) {

	var got map[string]any
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("decode: %v", err)
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: newOpenAIReasoningRoundTripper(cloneTransport(http.DefaultTransport))}
	raw := []byte(`{"model":"gpt-4o-mini","max_tokens":512,"temperature":0.2,"seed":7}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer res.Body.Close()

	if gotPath != "/v1/chat/completions" {
		t.Errorf("path = %q", gotPath)
	}
	if got["max_tokens"] != float64(512) {
		t.Errorf("max_tokens = %v, want 512", got["max_tokens"])
	}
	if got["temperature"] != 0.2 {
		t.Errorf("temperature = %v, want 0.2", got["temperature"])
	}
	if _, ok := got["max_completion_tokens"]; ok {
		t.Errorf("standard request gained max_completion_tokens: %v", got)
	}
	if got["seed"] != float64(7) {
		t.Errorf("seed = %v, want 7", got["seed"])
	}
}

func TestReasoningRoundTripper_leavesNonCompletionsAlone(t *testing.T) {

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path = %q, want /v1/messages", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: newOpenAIReasoningRoundTripper(cloneTransport(http.DefaultTransport))}
	raw := []byte(`{"model":"o3","max_tokens":400,"temperature":0.2}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/messages", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(WithOpenAIReasoning(req.Context()))

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer res.Body.Close()

	if got["max_tokens"] != float64(400) {
		t.Errorf("max_tokens = %v, want 400 on non-completions path", got["max_tokens"])
	}
	if got["temperature"] != 0.2 {
		t.Errorf("temperature = %v, want 0.2", got["temperature"])
	}
}

func TestReasoningRoundTripper_gpt5AndExistingCompletionTokens(t *testing.T) {

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	client := &http.Client{Transport: newOpenAIReasoningRoundTripper(cloneTransport(http.DefaultTransport))}
	raw := []byte(`{"model":"gpt-5-mini","max_tokens":400,"max_completion_tokens":256,"temperature":0.2,"reasoning_effort":"low"}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer res.Body.Close()

	if _, ok := got["max_tokens"]; ok {
		t.Errorf("max_tokens still present: %v", got)
	}
	if _, ok := got["temperature"]; ok {
		t.Errorf("temperature still present: %v", got)
	}
	if got["max_completion_tokens"] != float64(256) {
		t.Errorf("max_completion_tokens = %v, want existing 256", got["max_completion_tokens"])
	}
	if got["reasoning_effort"] != "low" {
		t.Errorf("reasoning_effort = %v, want low", got["reasoning_effort"])
	}
}
