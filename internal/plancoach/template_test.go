package plancoach_test

import (
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestRenderPlanStepTemplatePerLevelDistinct(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)

	n := plancoach.RenderPlanStepTemplate(facts, plancoach.LevelNudge)
	p := plancoach.RenderPlanStepTemplate(facts, plancoach.LevelPointer)
	a := plancoach.RenderPlanStepTemplate(facts, plancoach.LevelAnswer)

	if n == p || n == a || p == a {
		t.Fatalf("templates should differ: n=%q p=%q a=%q", n, p, a)
	}
	if strings.Contains(strings.ToLower(n), strings.ToLower(facts.BestSAN)) {
		t.Fatalf("nudge template leaked best move: %s", n)
	}
	if strings.Contains(strings.ToLower(p), strings.ToLower(facts.BestSAN)) {
		t.Fatalf("pointer template leaked best move: %s", p)
	}
	if !strings.Contains(a, facts.BestSAN) {
		t.Fatalf("answer template should include best move: %s", a)
	}
}

func TestRenderPlanStepTemplateNotPlanCheckSummary(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	_, summary := plancheck.RenderPlanTemplates(facts.Result)
	for _, level := range []plancoach.Level{plancoach.LevelNudge, plancoach.LevelPointer, plancoach.LevelAnswer} {
		tpl := plancoach.RenderPlanStepTemplate(facts, level)
		if tpl == summary {
			t.Fatalf("%s template reused plancheck summary", level)
		}
	}
}

func TestTemplatesPassVerifier(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	for _, level := range []plancoach.Level{plancoach.LevelNudge, plancoach.LevelPointer, plancoach.LevelAnswer} {
		tpl := plancoach.RenderPlanStepTemplate(facts, level)
		if errs := plancoach.VerifyPlanOutput(facts, level, tpl); len(errs) > 0 {
			t.Fatalf("%s template failed verify: %v text=%q", level, errs, tpl)
		}
	}
}