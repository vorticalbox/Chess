package plancoach_test

import (
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/plancoach"
)

func TestStockfishC6PlanCoachWithholdsBestMove(t *testing.T) {
	facts := c6PlanCoachFacts(t)
	for _, level := range []plancoach.Level{plancoach.LevelNudge, plancoach.LevelPointer} {
		tpl := plancoach.RenderPlanStepTemplate(facts, level)
		if errs := plancoach.VerifyPlanOutput(facts, level, tpl); len(errs) > 0 {
			t.Fatalf("%s template: %v %q", level, errs, tpl)
		}
		if strings.Contains(strings.ToLower(tpl), strings.ToLower(facts.BestSAN)) {
			t.Fatalf("%s template leaked %s", level, facts.BestSAN)
		}
		prompt := plancoach.BuildPlanCoachPrompt(facts, level)
		if strings.Contains(prompt, facts.BestSAN) {
			t.Fatalf("%s prompt leaked best SAN", level)
		}
	}
}