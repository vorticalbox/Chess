package planchat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/plancoach"
)

const coachModePlanChat = "plan_chat"

// ChatTurn is one user or coach message in the active position window.
type ChatTurn struct {
	Role    string
	Content string
}

// ChatInput is assembled by the session before ChatAboutPlan.
type ChatInput struct {
	FEN              string
	HumanColor       string
	AllowAnswer      bool
	RevealAnswer     bool
	ActivePlanFacts  *plancoach.PlanCoachFacts
	ChatLineFacts    *plancoach.PlanCoachFacts
	ChatTurns        []ChatTurn
	Extract          ExtractResult
}

// ChatOpts configures ChatAboutPlan.
type ChatOpts struct {
	Model  string
	Logger *slog.Logger
	Tools  []coachllm.ToolDef
}

// ChatResult is the outcome of ChatAboutPlan.
type ChatResult struct {
	Content        string
	ToolCalls      []coachllm.ToolCall
	Fallback       bool
	FallbackReason string
	Attempts       int
	AllowAnswer    bool
}

var (
	reRevealBestMove     = regexp.MustCompile(`(?i)\bwhat(?:'s| is) the best move\b`)
	reRevealTellAnswer   = regexp.MustCompile(`(?i)\btell me the answer\b`)
	reRevealPlayInstead  = regexp.MustCompile(`(?i)\bwhat should i play instead\b`)
	reRevealShowAnswer   = regexp.MustCompile(`(?i)\bshow me the answer\b`)
)

// ChatAboutPlan generates a verified plan-chat reply for one user turn.
func ChatAboutPlan(
	ctx context.Context,
	llm coachllm.CoachLLM,
	input ChatInput,
	opts ChatOpts,
) (ChatResult, error) {
	effectiveAllow := input.AllowAnswer || input.RevealAnswer || messageRequestsReveal(input.ChatTurns)
	explicitReveal := input.RevealAnswer || messageRequestsReveal(input.ChatTurns)
	if input.Extract.Kind == ExtractAmbiguous && !explicitReveal {
		return ChatResult{
			Content:     RenderAmbiguousTemplate(),
			Attempts:    1,
			AllowAnswer: effectiveAllow,
		}, nil
	}
	if input.Extract.Kind == ExtractIllegal {
		return ChatResult{
			Content:     RenderIllegalTemplate(input.Extract.Token),
			Attempts:    1,
			AllowAnswer: effectiveAllow,
		}, nil
	}

	model := strings.TrimSpace(opts.Model)
	if model == "" && llm != nil {
		model = llm.DefaultModel()
	}
	if model == "" || llm == nil {
		tpl := RenderChatFallbackTemplate(input.ActivePlanFacts)
		coachllm.LogFallback(opts.Logger, coachModePlanChat, "", "no LLM model configured")
		return ChatResult{
			Content:        tpl,
			Fallback:       true,
			FallbackReason: "no LLM model configured",
			Attempts:       1,
			AllowAnswer:    effectiveAllow,
		}, nil
	}

	prompt := BuildPlanChatPrompt(input, effectiveAllow)
	var attempt1Errs []string

	tryOnce := func(retryErrors []string) (text string, toolCalls []coachllm.ToolCall, emptyAfterStrip bool, evalCount, promptEval int, doneReason string, err error) {
		user := prompt
		if len(retryErrors) > 0 {
			user += "\n\nFix these verification errors:\n"
			for _, e := range retryErrors {
				user += "- " + e + "\n"
			}
		}
		resp, err := llm.Chat(ctx, coachllm.ChatRequest{
			Model:    model,
			System:   planChatSystem,
			Messages: []coachllm.ChatMessage{{Role: "user", Content: user}},
			Tools:    opts.Tools,
		})
		if err != nil {
			return "", nil, false, 0, 0, "", err
		}
		stripped := coachllm.StripThinking(resp.Content)
		toolCalls = append([]coachllm.ToolCall(nil), resp.ToolCalls...)
		if stripped == "" && len(toolCalls) > 0 {
			return "", toolCalls, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
		}
		if stripped == "" {
			return "", nil, true, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
		}
		if errs := VerifyPlanChatOutput(input.FEN, input.ActivePlanFacts, input.ChatLineFacts, effectiveAllow, stripped); len(errs) > 0 {
			return "", nil, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, verificationError{errs: errs}
		}
		return stripped, toolCalls, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
	}

	resolveSuccessOrTemplate := func(text string, toolCalls []coachllm.ToolCall, empty bool, evalCount, promptEval int, doneReason string, attempts int) (ChatResult, error) {
		if empty {
			coachllm.LogFallbackUsage(opts.Logger, coachModePlanChat, model, "empty_after_strip", evalCount, promptEval)
			return chatTemplateFallback(input, model, opts, "empty_after_strip", attempts, effectiveAllow)
		}
		if strings.EqualFold(doneReason, "length") {
			coachllm.LogFallbackUsage(opts.Logger, coachModePlanChat, model, "truncated: DoneReason=length", evalCount, promptEval)
			return chatTemplateFallback(input, model, opts, "truncated: DoneReason=length", attempts, effectiveAllow)
		}
		return ChatResult{Content: text, ToolCalls: toolCalls, Attempts: attempts, AllowAnswer: effectiveAllow}, nil
	}

	text, toolCalls, empty, evalCount, promptEval, doneReason, err := tryOnce(nil)
	if err == nil {
		return resolveSuccessOrTemplate(text, toolCalls, empty, evalCount, promptEval, doneReason, 1)
	}
	var verr verificationError
	if !errors.As(err, &verr) {
		return chatTemplateFallback(input, model, opts, "llm chat failed", 1, effectiveAllow)
	}
	attempt1Errs = verr.errs

	text, toolCalls, empty, evalCount, promptEval, doneReason, err = tryOnce(attempt1Errs)
	if err == nil {
		return resolveSuccessOrTemplate(text, toolCalls, empty, evalCount, promptEval, doneReason, 2)
	}
	if !errors.As(err, &verr) {
		return chatTemplateFallback(input, model, opts, "llm chat failed on retry", 2, effectiveAllow)
	}

	combined := fmt.Sprintf("attempt1: %s; attempt2: %s",
		strings.Join(attempt1Errs, "; "),
		strings.Join(verr.errs, "; "),
	)
	coachllm.LogFallback(opts.Logger, coachModePlanChat, model, combined)
	return ChatResult{
		Content:        RenderChatFallbackTemplate(input.ActivePlanFacts),
		Fallback:       true,
		FallbackReason: combined,
		Attempts:       2,
		AllowAnswer:    effectiveAllow,
	}, nil
}

type verificationError struct {
	errs []string
}

func (e verificationError) Error() string {
	return "verification failed: " + strings.Join(e.errs, "; ")
}

func chatTemplateFallback(input ChatInput, model string, opts ChatOpts, reason string, attempts int, allowAnswer bool) (ChatResult, error) {
	coachllm.LogFallback(opts.Logger, coachModePlanChat, model, reason)
	return ChatResult{
		Content:        RenderChatFallbackTemplate(input.ActivePlanFacts),
		Fallback:       true,
		FallbackReason: reason,
		Attempts:       attempts,
		AllowAnswer:    allowAnswer,
	}, nil
}

func messageRequestsReveal(turns []ChatTurn) bool {
	for i := len(turns) - 1; i >= 0; i-- {
		if strings.EqualFold(strings.TrimSpace(turns[i].Role), "user") {
			return userMessageRequestsReveal(turns[i].Content)
		}
	}
	return false
}

func userMessageRequestsReveal(message string) bool {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return false
	}
	return reRevealBestMove.MatchString(msg) ||
		reRevealTellAnswer.MatchString(msg) ||
		reRevealPlayInstead.MatchString(msg) ||
		reRevealShowAnswer.MatchString(msg)
}

// PlanFactsForVisuals picks chat-line facts over the active saved plan.
func PlanFactsForVisuals(input ChatInput) *plancoach.PlanCoachFacts {
	if input.ChatLineFacts != nil {
		return input.ChatLineFacts
	}
	return input.ActivePlanFacts
}

// PlayerMentionText concatenates user chat turns for open_fork mention checks.
func PlayerMentionText(turns []ChatTurn) string {
	var b strings.Builder
	for _, t := range turns {
		if strings.EqualFold(strings.TrimSpace(t.Role), "user") {
			b.WriteString(t.Content)
			b.WriteByte(' ')
		}
	}
	return strings.TrimSpace(b.String())
}