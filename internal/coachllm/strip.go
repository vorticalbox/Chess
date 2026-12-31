package coachllm

import (
	"regexp"
	"strings"
)

// closedThinkBlock matches a complete <think>...</think> span, including
// newlines. Matching is case-insensitive so provider tags still strip.
var closedThinkBlock = regexp.MustCompile(`(?is)<think>.*?</think>`)

// StripThinking removes closed <think>...</think> blocks and an unclosed
// think block. An unclosed think consumes the remainder of the reply, so
// stripped Content is empty when the model never closed the tag. Surrounding
// whitespace is trimmed so a leading think block does not leave a blank line.
func StripThinking(text string) string {
	text = closedThinkBlock.ReplaceAllString(text, "")
	if i := indexOpenThink(text); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}

func indexOpenThink(text string) int {
	return strings.Index(strings.ToLower(text), "<think>")
}
