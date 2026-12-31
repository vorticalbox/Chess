package coachllm

import "testing"

func TestStripThinking_closed(t *testing.T) {
	t.Parallel()

	got := StripThinking("<think>internal reasoning</think>\nWhite develops the knight.")
	want := "White develops the knight."
	if got != want {
		t.Fatalf("StripThinking closed = %q, want %q", got, want)
	}

	got = StripThinking("Lead-in. <think>hidden</think> After.")
	want = "Lead-in.  After."
	if got != want {
		t.Fatalf("StripThinking mid-text closed = %q, want %q", got, want)
	}

	got = StripThinking("<think>one</think>Keep<think>two</think>")
	want = "Keep"
	if got != want {
		t.Fatalf("StripThinking multiple closed = %q, want %q", got, want)
	}
}

func TestStripThinking_unclosed(t *testing.T) {
	t.Parallel()

	got := StripThinking("<think>long reasoning cut off at token limit")
	if got != "" {
		t.Fatalf("StripThinking unclosed = %q, want empty", got)
	}

	got = StripThinking("  <think>still thinking")
	if got != "" {
		t.Fatalf("StripThinking unclosed with leading space = %q, want empty", got)
	}

	got = StripThinking("<think>done</think>\nVisible.\n<think>cut off")
	if got != "Visible." {
		t.Fatalf("StripThinking closed then unclosed = %q, want Visible.", got)
	}
}
