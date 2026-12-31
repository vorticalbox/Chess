package coachllm

import (
	"strings"
	"testing"
)

func TestNormalizeBaseURL_trimsTrailingSlashes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in, want string
	}{
		{"http://127.0.0.1:11434", "http://127.0.0.1:11434"},
		{"http://127.0.0.1:11434/", "http://127.0.0.1:11434"},
		{"http://127.0.0.1:11434///", "http://127.0.0.1:11434"},
		{"  https://api.openai.com/v1/  ", "https://api.openai.com/v1"},
		{"https://api.anthropic.com/v1/", "https://api.anthropic.com/v1"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := normalizeBaseURL(tc.in); got != tc.want {
			t.Errorf("normalizeBaseURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestChatCompletionsBaseURL_withAndWithoutV1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in, want string
	}{
		{"http://127.0.0.1:1234", "http://127.0.0.1:1234/v1"},
		{"http://127.0.0.1:1234/", "http://127.0.0.1:1234/v1"},
		{"http://127.0.0.1:1234/v1", "http://127.0.0.1:1234/v1"},
		{"http://127.0.0.1:1234/v1/", "http://127.0.0.1:1234/v1"},
		{"https://api.openai.com", "https://api.openai.com/v1"},
		{"https://api.openai.com/", "https://api.openai.com/v1"},
		{"https://api.openai.com/v1", "https://api.openai.com/v1"},
		{"https://api.openai.com/v1/", "https://api.openai.com/v1"},
		{"http://127.0.0.1:11434", "http://127.0.0.1:11434/v1"},
		{"http://127.0.0.1:11434/v1/", "http://127.0.0.1:11434/v1"},
	}
	for _, tc := range cases {
		got := chatCompletionsBaseURL(tc.in)
		if got != tc.want {
			t.Errorf("chatCompletionsBaseURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if !strings.HasSuffix(got, "/v1") {
			t.Errorf("chatCompletionsBaseURL(%q) = %q, want suffix /v1", tc.in, got)
		}
		if strings.Contains(got, "/v1/v1") {
			t.Errorf("chatCompletionsBaseURL(%q) = %q, doubled /v1", tc.in, got)
		}
	}
}

func TestAnthropicOriginURL_preservesOptionalV1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in, want string
	}{
		{"https://api.anthropic.com", "https://api.anthropic.com"},
		{"https://api.anthropic.com/", "https://api.anthropic.com"},
		{"https://api.anthropic.com/v1", "https://api.anthropic.com/v1"},
		{"https://api.anthropic.com/v1/", "https://api.anthropic.com/v1"},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080"},
		{"http://127.0.0.1:8080/v1/", "http://127.0.0.1:8080/v1"},
	}
	for _, tc := range cases {
		if got := anthropicOriginURL(tc.in); got != tc.want {
			t.Errorf("anthropicOriginURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestListModelsURL_doesNotDoubleV1(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in, want string
	}{
		{"https://api.openai.com", "https://api.openai.com/v1/models"},
		{"https://api.openai.com/", "https://api.openai.com/v1/models"},
		{"https://api.openai.com/v1", "https://api.openai.com/v1/models"},
		{"https://api.openai.com/v1/", "https://api.openai.com/v1/models"},
		{"http://127.0.0.1:1234", "http://127.0.0.1:1234/v1/models"},
		{"http://127.0.0.1:1234/v1/", "http://127.0.0.1:1234/v1/models"},
		{"http://127.0.0.1:11434", "http://127.0.0.1:11434/v1/models"},
		{"http://127.0.0.1:11434/v1", "http://127.0.0.1:11434/v1/models"},
		{"https://api.anthropic.com", "https://api.anthropic.com/v1/models"},
		{"https://api.anthropic.com/", "https://api.anthropic.com/v1/models"},
		{"https://api.anthropic.com/v1", "https://api.anthropic.com/v1/models"},
		{"https://api.anthropic.com/v1/", "https://api.anthropic.com/v1/models"},
	}
	for _, tc := range cases {
		got := listModelsURL(tc.in)
		if got != tc.want {
			t.Errorf("listModelsURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if strings.Contains(got, "/v1/v1") {
			t.Errorf("listModelsURL(%q) = %q, doubled /v1", tc.in, got)
		}
	}
}
