package planchat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func manualC6Facts(t *testing.T) plancoach.PlanCoachFacts {
	t.Helper()
	// Reuse the same fixture shape as plancoach tests via local construction.
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	bestMove, err := chess.SAN().Decode(pos, "Qxe5")
	if err != nil {
		t.Fatal(err)
	}
	bestUCI, err := chess.UCI().Encode(pos, bestMove)
	if err != nil {
		t.Fatal(err)
	}
	return plancoach.PlanCoachFacts{
		Holds:             false,
		BreakKind:         "player_blunder",
		BreakPlayerSAN:    "c6",
		BreakPlayerUCI:    "c7c6",
		TroublePiece:      "pawn",
		TroubleTo:         "c6",
		ConsequenceClass:  plancoach.ConsequenceCapture,
		BestSAN:           "Qxe5",
		BestUCI:           bestUCI,
		BestOrigin:        bestMove.From().String(),
		BestDest:          bestMove.To().String(),
		BestPiece:         "queen",
		BestIsCapture:     true,
		BestCapturedPiece: "knight",
		BestPV:            []string{"Qxe5"},
		PlanFENs:          []string{c6FEN, c6FEN},
		Result: plancheck.Result{
			StartFEN: c6FEN,
			Plies: []plancheck.PlyResult{{
				SAN: "c6",
				UCI: "c7c6",
			}},
		},
	}
}

func TestChatAboutPlanOffline(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	res, err := planchat.ChatAboutPlan(context.Background(), nil, planchat.ChatInput{
		FEN:             c6FEN,
		ActivePlanFacts: &facts,
		Extract:         planchat.ExtractResult{Kind: planchat.ExtractNone},
	}, planchat.ChatOpts{Model: ""})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Fallback || res.FallbackReason != "no LLM model configured" || res.Content == "" {
		t.Fatalf("unexpected %+v", res)
	}
}

func TestChatAboutPlanRetryThenTemplate(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	calls := 0
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		calls++
		return coachllm.ChatResponse{Content: "Just play " + facts.BestSAN}, nil
	}

	res, err := planchat.ChatAboutPlan(context.Background(), llm, planchat.ChatInput{
		FEN:             c6FEN,
		AllowAnswer:     false,
		ActivePlanFacts: &facts,
		Extract:         planchat.ExtractResult{Kind: planchat.ExtractNone},
		ChatTurns: []planchat.ChatTurn{{
			Role:    "user",
			Content: "Why is c6 bad?",
		}},
	}, planchat.ChatOpts{Model: "fake-model"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	if !res.Fallback || res.Attempts != 2 {
		t.Fatalf("unexpected %+v", res)
	}
	if strings.Contains(res.Content, facts.BestSAN) {
		t.Fatalf("leaked best move in content: %q", res.Content)
	}
	tpl := planchat.RenderChatFallbackTemplate(&facts)
	if res.Content != tpl {
		t.Fatalf("content should be chat fallback template")
	}
}

func TestChatAboutPlanAmbiguousNoLLM(t *testing.T) {
	t.Parallel()
	calls := 0
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		calls++
		return coachllm.ChatResponse{Content: "ok"}, nil
	}
	res, err := planchat.ChatAboutPlan(context.Background(), llm, planchat.ChatInput{
		FEN:     c6FEN,
		Extract: planchat.ExtractResult{Kind: planchat.ExtractAmbiguous},
		ChatTurns: []planchat.ChatTurn{{
			Role:    "user",
			Content: "What if I push a pawn?",
		}},
	}, planchat.ChatOpts{Model: "fake-model"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("Chat called %d times", calls)
	}
	if res.Fallback || res.Content != planchat.RenderAmbiguousTemplate() {
		t.Fatalf("unexpected %+v", res)
	}
}

func TestChatAboutPlanRevealInsteadCallsLLMWithBestMove(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{
		"What should I play instead?",
		"Okay, what should I play instead?",
	} {
		msg := msg
		t.Run(msg, func(t *testing.T) {
			t.Parallel()
			calls := 0
			var lastReq coachllm.ChatRequest
			llm := coachllm.NewFakeCoachLLM()
			llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
				calls++
				lastReq = req
				return coachllm.ChatResponse{Content: "Play " + facts.BestSAN + " to win material."}, nil
			}
			ext := planchat.ExtractChatMoves(pos, msg)
			if ext.Kind != planchat.ExtractNone {
				t.Fatalf("extract kind = %q, want none", ext.Kind)
			}
			res, err := planchat.ChatAboutPlan(context.Background(), llm, planchat.ChatInput{
				FEN:             c6FEN,
				RevealAnswer:    true,
				ActivePlanFacts: &facts,
				Extract:         ext,
				ChatTurns: []planchat.ChatTurn{{
					Role:    "user",
					Content: msg,
				}},
			}, planchat.ChatOpts{Model: "fake-model"})
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("llm calls = %d, want 1", calls)
			}
			if !res.AllowAnswer {
				t.Fatalf("allowAnswer false: %+v", res)
			}
			if res.Content == planchat.RenderAmbiguousTemplate() {
				t.Fatal("got ambiguity template on explicit reveal")
			}
			user := lastReq.Messages[len(lastReq.Messages)-1].Content
			if !strings.Contains(user, facts.BestSAN) {
				t.Fatalf("prompt missing best move:\n%s", user)
			}
		})
	}
}

func TestBuildPlanChatPromptOmitsQxe5OnConceptualC6(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	msg := "I played c6 to kick the queen and keep my pawns solid"
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	ext := planchat.ExtractChatMoves(pos, msg)
	if ext.Kind != planchat.ExtractNone {
		t.Fatalf("extract kind = %q, want none", ext.Kind)
	}
	prompt := planchat.BuildPlanChatPrompt(planchat.ChatInput{
		FEN:             c6FEN,
		AllowAnswer:     false,
		ActivePlanFacts: &facts,
		Extract:         ext,
		ChatTurns: []planchat.ChatTurn{{
			Role:    "user",
			Content: msg,
		}},
	}, false)
	if strings.Contains(prompt, "Qxe5") || strings.Contains(strings.ToLower(prompt), "better move") {
		t.Fatalf("prompt leaked withheld best move:\n%s", prompt)
	}
}