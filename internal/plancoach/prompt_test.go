package plancoach_test

import (
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/plancoach"
)

func TestBuildPlanCoachPromptOmitsBestMoveAtNudgeAndPointer(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)

	for _, level := range []plancoach.Level{plancoach.LevelNudge, plancoach.LevelPointer} {
		prompt := plancoach.BuildPlanCoachPrompt(facts, level)
		lower := strings.ToLower(prompt)
		if strings.Contains(prompt, facts.BestSAN) || strings.Contains(lower, strings.ToLower(facts.BestUCI)) {
			t.Fatalf("%s prompt leaked best move: %s", level, prompt)
		}
		if strings.Contains(lower, "better move:") {
			t.Fatalf("%s prompt contains better move block: %s", level, prompt)
		}
	}
}

func TestBuildPlanCoachPromptAnswerIncludesNoteRuleAndBestMove(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	facts.Note = ""

	prompt := plancoach.BuildPlanCoachPrompt(facts, plancoach.LevelAnswer)
	if !strings.Contains(prompt, "did not leave a note") {
		t.Fatalf("missing empty-note rule: %s", prompt)
	}
	if !strings.Contains(prompt, facts.BestSAN) {
		t.Fatalf("answer prompt missing best SAN: %s", prompt)
	}
	if !strings.Contains(strings.ToLower(prompt), strings.ToLower(facts.BestUCI)) {
		t.Fatalf("answer prompt missing best UCI: %s", prompt)
	}
}

func TestBuildPlanCoachPromptAnswerUsesNoteVerbatim(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	facts.Note = "kick the queen"

	prompt := plancoach.BuildPlanCoachPrompt(facts, plancoach.LevelAnswer)
	if !strings.Contains(prompt, "kick the queen") {
		t.Fatalf("missing player note: %s", prompt)
	}
}