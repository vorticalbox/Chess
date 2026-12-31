package coachllm

import "testing"

func TestIsOpenAIReasoningModel_prefixes(t *testing.T) {
	t.Parallel()

	cfg := Config{}
	cases := []struct {
		model string
		want  bool
	}{
		{"o1", true},
		{"o1-preview", true},
		{"O3", true},
		{"o3-mini", true},
		{"o4-mini", true},
		{"gpt-5", true},
		{"gpt-5-mini", true},
		{"GPT-5", true},
		{"gpt-4o-mini", false},
		{"qwen3:8b", false},
		{"claude-sonnet-4-6", false},
		{"", false},
	}
	for _, tc := range cases {
		got := IsOpenAIReasoningModel(tc.model, cfg)
		if got != tc.want {
			t.Fatalf("IsOpenAIReasoningModel(%q) = %v, want %v", tc.model, got, tc.want)
		}
	}
}

func TestIsOpenAIReasoningModel_configOverride(t *testing.T) {
	t.Parallel()

	cfg := Config{ReasoningModel: true}
	if !IsOpenAIReasoningModel("custom-local-model", cfg) {
		t.Fatal("IsOpenAIReasoningModel with ReasoningModel=true = false, want true")
	}
	if !IsOpenAIReasoningModel("", cfg) {
		t.Fatal("IsOpenAIReasoningModel empty model with ReasoningModel=true = false, want true")
	}
}

func TestReasoningEffort_mapping(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want string
	}{
		{"low", "low"},
		{"MEDIUM", "medium"},
		{" high ", "high"},
		{"", ""},
		{"max", ""},
	}
	for _, tc := range cases {
		got := ReasoningEffort(Config{ReasoningEffort: tc.in})
		if got != tc.want {
			t.Fatalf("ReasoningEffort(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
