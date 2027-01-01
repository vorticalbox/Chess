package plancoach

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/vorticalbox/chess/internal/coachllm"
)

const coachModePlanCoach = "plan_coach"

// CoachPlan generates verified plan coaching prose for one disclosure level.
func CoachPlan(
	ctx context.Context,
	llm coachllm.CoachLLM,
	facts PlanCoachFacts,
	level Level,
	opts CoachOpts,
) (CoachResult, error) {
	model := strings.TrimSpace(opts.Model)
	if model == "" && llm != nil {
		model = llm.DefaultModel()
	}
	if model == "" || llm == nil {
		tpl := RenderPlanStepTemplate(facts, level)
		coachllm.LogFallback(opts.Logger, coachModePlanCoach, "", "no LLM model configured")
		return CoachResult{
			Content:        tpl,
			Fallback:       true,
			FallbackReason: "no LLM model configured",
			Attempts:       1,
		}, nil
	}

	prompt := BuildPlanCoachPrompt(facts, level)
	var attempt1Errs []string

	tryOnce := func(retryErrors []string) (text string, emptyAfterStrip bool, evalCount, promptEval int, doneReason string, err error) {
		user := prompt
		if len(retryErrors) > 0 {
			user += "\n\nFix these verification errors:\n"
			for _, e := range retryErrors {
				user += "- " + e + "\n"
			}
		}
		resp, err := llm.Chat(ctx, coachllm.ChatRequest{
			Model:    model,
			System:   planCoachSystem,
			Messages: []coachllm.ChatMessage{{Role: "user", Content: user}},
		})
		if err != nil {
			return "", false, 0, 0, "", err
		}
		stripped := coachllm.StripThinking(resp.Content)
		if stripped == "" {
			return "", true, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
		}
		if errs := VerifyPlanOutput(facts, level, stripped); len(errs) > 0 {
			return "", false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, verificationError{errs: errs}
		}
		return stripped, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
	}

	resolveSuccessOrTemplate := func(text string, empty bool, evalCount, promptEval int, doneReason string, attempts int) (CoachResult, error) {
		if empty {
			coachllm.LogFallbackUsage(opts.Logger, coachModePlanCoach, model, "empty_after_strip", evalCount, promptEval)
			return templateFallback(facts, level, model, opts, "empty_after_strip", attempts)
		}
		if strings.EqualFold(doneReason, "length") {
			coachllm.LogFallbackUsage(opts.Logger, coachModePlanCoach, model, "truncated: DoneReason=length", evalCount, promptEval)
			return templateFallback(facts, level, model, opts, "truncated: DoneReason=length", attempts)
		}
		return CoachResult{Content: text, Attempts: attempts}, nil
	}

	text, empty, evalCount, promptEval, doneReason, err := tryOnce(nil)
	if err == nil {
		return resolveSuccessOrTemplate(text, empty, evalCount, promptEval, doneReason, 1)
	}
	var verr verificationError
	if !errors.As(err, &verr) {
		tpl := RenderPlanStepTemplate(facts, level)
		reason := "llm chat failed"
		coachllm.LogFallback(opts.Logger, coachModePlanCoach, model, reason)
		return CoachResult{Content: tpl, Fallback: true, FallbackReason: reason, Attempts: 1}, nil
	}
	attempt1Errs = verr.errs

	text, empty, evalCount, promptEval, doneReason, err = tryOnce(attempt1Errs)
	if err == nil {
		return resolveSuccessOrTemplate(text, empty, evalCount, promptEval, doneReason, 2)
	}
	if !errors.As(err, &verr) {
		tpl := RenderPlanStepTemplate(facts, level)
		reason := "llm chat failed on retry"
		coachllm.LogFallback(opts.Logger, coachModePlanCoach, model, reason)
		return CoachResult{Content: tpl, Fallback: true, FallbackReason: reason, Attempts: 2}, nil
	}

	combined := fmt.Sprintf("attempt1: %s; attempt2: %s",
		strings.Join(attempt1Errs, "; "),
		strings.Join(verr.errs, "; "),
	)
	coachllm.LogFallback(opts.Logger, coachModePlanCoach, model, combined)
	return CoachResult{
		Content:        RenderPlanStepTemplate(facts, level),
		Fallback:       true,
		FallbackReason: combined,
		Attempts:       2,
	}, nil
}

type verificationError struct {
	errs []string
}

func (e verificationError) Error() string {
	return "verification failed: " + strings.Join(e.errs, "; ")
}

func templateFallback(facts PlanCoachFacts, level Level, model string, opts CoachOpts, reason string, attempts int) (CoachResult, error) {
	coachllm.LogFallback(opts.Logger, coachModePlanCoach, model, reason)
	return CoachResult{
		Content:        RenderPlanStepTemplate(facts, level),
		Fallback:       true,
		FallbackReason: reason,
		Attempts:       attempts,
	}, nil
}