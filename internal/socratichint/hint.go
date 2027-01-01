package socratichint

import (
	"context"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
)

// GenerateSocraticHint returns a verified hint or a labeled template fallback.
func GenerateSocraticHint(ctx context.Context, analysis engine.AnalysisEngine, llm coachllm.CoachLLM, pos *chess.Position, moveHistory []string, opts HintOpts) (HintResult, error) {
	if pos == nil {
		return HintResult{}, errNilPosition
	}
	if analysis == nil {
		return HintResult{}, errNilAnalysis
	}
	if opts.Level < Level1 || opts.Level > Level3 {
		return HintResult{}, errBadLevel
	}
	if llm == nil {
		llm = coachllm.NewFakeCoachLLM()
	}

	data, err := computeSocraticHintData(ctx, analysis, opts.StartFEN, pos, moveHistory, hintAnalysisNodes)
	if err != nil {
		return HintResult{}, err
	}

	tpl := func(reason string) HintResult {
		content := RenderHintTemplate(data, opts.Level)
		return HintResult{
			FallbackResult: coachllm.FallbackResult{Fallback: true, FallbackReason: reason},
			Content:        content,
			Level:          opts.Level,
			Attempts:       1,
		}
	}

	model := strings.TrimSpace(opts.Model)
	if model == "" {
		coachllm.LogFallback(opts.Logger, coachModeHint, "", "no LLM model configured")
		return tpl("no LLM model configured"), nil
	}

	prompt := BuildSocraticHintPrompt(data, opts.Level)
	var attempt1Errs []string

	tryOnce := func(extra string) (text string, toolCalls []coachllm.ToolCall, empty bool, evalCount, promptEval int, doneReason string, err error) {
		user := prompt
		if extra != "" {
			user = extra + "\n\n" + prompt
		}
		resp, err := llm.Chat(ctx, coachllm.ChatRequest{
			Model:    model,
			System:   hintSystem,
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
		if errs := VerifySocraticHint(data, pos, stripped); len(errs) > 0 {
			return "", nil, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, verifyError(errs)
		}
		return stripped, toolCalls, false, resp.EvalCount, resp.PromptEvalCount, resp.DoneReason, nil
	}

	text, toolCalls, empty, evalCount, promptEval, doneReason, err := tryOnce("")
	if err == nil && !empty {
		return HintResult{
			Content:   text,
			ToolCalls: toolCalls,
			Level:     opts.Level,
			Attempts:  1,
		}, nil
	}
	if empty {
		reason := "empty_after_strip"
		if doneReason == "length" {
			reason = "truncated: DoneReason=length"
		}
		coachllm.LogFallbackUsage(opts.Logger, coachModeHint, model, reason, evalCount, promptEval)
		return tpl(reason), nil
	}
	if verr, ok := err.(*verifyFail); ok {
		attempt1Errs = verr.errors
	} else if err != nil {
		coachllm.LogFallback(opts.Logger, coachModeHint, model, err.Error())
		return tpl(err.Error()), nil
	}

	retryPrompt := "Fix these verification errors:\n- " + strings.Join(attempt1Errs, "\n- ")
	text, toolCalls, empty, evalCount, promptEval, doneReason, err = tryOnce(retryPrompt)
	if err == nil && !empty {
		return HintResult{
			Content:   text,
			ToolCalls: toolCalls,
			Level:     opts.Level,
			Attempts:  2,
		}, nil
	}
	var attempt2Errs []string
	if empty {
		reason := "empty_after_strip"
		if doneReason == "length" {
			reason = "truncated: DoneReason=length"
		}
		coachllm.LogFallbackUsage(opts.Logger, coachModeHint, model, reason, evalCount, promptEval)
		return tpl(reason), nil
	}
	if verr, ok := err.(*verifyFail); ok {
		attempt2Errs = verr.errors
	} else if err != nil {
		coachllm.LogFallback(opts.Logger, coachModeHint, model, err.Error())
		return tpl(err.Error()), nil
	}

	combined := formatBothAttempts(attempt1Errs, attempt2Errs)
	coachllm.LogFallback(opts.Logger, coachModeHint, model, combined)
	return HintResult{
		FallbackResult: coachllm.FallbackResult{Fallback: true, FallbackReason: combined},
		Content:        RenderHintTemplate(data, opts.Level),
		Level:          opts.Level,
		Attempts:       2,
	}, nil
}

// RevealHintAnswer formats the best move when the player explicitly requests it.
func RevealHintAnswer(data HintData, pos *chess.Position) RevealAnswer {
	if len(data.Candidates) == 0 || pos == nil {
		return RevealAnswer{
			FallbackResult: coachllm.FallbackResult{Fallback: true, FallbackReason: "no candidate moves"},
			Content:        "No legal move is available in this position.",
			Attempts:       1,
		}
	}
	best := data.Candidates[0]
	san := best.SANVariants[0]
	if len(best.Line.SAN) > 0 {
		san = best.Line.SAN[0]
	}
	content := fmt.Sprintf("Play %s.", san)
	if dest := best.DestSquare; dest != "" {
		if piece := pos.Board().Piece(best.moveToSquare()); piece != chess.NoPiece && piece.Color() != pos.Turn() {
			content = fmt.Sprintf("Play %s, taking the %s on %s.", san, pieceName(piece.Type()), dest)
		}
	}
	return RevealAnswer{
		Content:  content,
		BestSAN:  san,
		BestUCI:  best.UCI,
		Attempts: 1,
	}
}

func (c HintCandidate) moveToSquare() chess.Square {
	sq, _ := chess.ParseSquare(c.DestSquare)
	return sq
}

type verifyFail struct{ errors []string }

func (e *verifyFail) Error() string { return strings.Join(e.errors, "; ") }

func verifyError(errs []string) error {
	if len(errs) == 0 {
		return fmt.Errorf("verification failed")
	}
	return &verifyFail{errors: append([]string(nil), errs...)}
}

func formatBothAttempts(first, second []string) string {
	return fmt.Sprintf("attempt1: %s; attempt2: %s", strings.Join(first, "; "), strings.Join(second, "; "))
}