package plancoach_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/plancoach"
)

func TestCoachPlanOfflineWithoutModel(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	res, err := plancoach.CoachPlan(context.Background(), nil, facts, plancoach.LevelNudge, plancoach.CoachOpts{Model: ""})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Fallback || res.Content == "" {
		t.Fatalf("unexpected %+v", res)
	}
	if res.FallbackReason != "no LLM model configured" {
		t.Fatalf("reason %q", res.FallbackReason)
	}
}

func TestCoachPlanRetryThenTemplate(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	calls := 0
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		calls++
		return coachllm.ChatResponse{Content: "Just play " + facts.BestSAN}, nil
	}

	res, err := plancoach.CoachPlan(context.Background(), llm, facts, plancoach.LevelNudge, plancoach.CoachOpts{Model: "fake-model"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	if !res.Fallback || res.Attempts != 2 {
		t.Fatalf("unexpected %+v", res)
	}
	if !strings.Contains(res.FallbackReason, "attempt1:") || !strings.Contains(res.FallbackReason, "attempt2:") {
		t.Fatalf("combined reason missing attempts: %q", res.FallbackReason)
	}
	tpl := plancoach.RenderPlanStepTemplate(facts, plancoach.LevelNudge)
	if res.Content != tpl {
		t.Fatalf("content should be per-level template")
	}
}

func TestCoachPlanLogsBothFailureReasons(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		if strings.Contains(req.Messages[0].Content, "Fix these") {
			return coachllm.ChatResponse{Content: "capture on e5"}, nil
		}
		return coachllm.ChatResponse{Content: facts.BestSAN}, nil
	}

	_, err := plancoach.CoachPlan(context.Background(), llm, facts, plancoach.LevelPointer, plancoach.CoachOpts{
		Model:  "fake-model",
		Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := decodeFallbackLog(t, buf.Bytes())
	if rec["mode"] != "plan_coach" {
		t.Fatalf("mode = %#v", rec["mode"])
	}
	reason, _ := rec["reason"].(string)
	if !strings.Contains(reason, "attempt1:") || !strings.Contains(reason, "attempt2:") {
		t.Fatalf("log reason = %q", reason)
	}
	if !strings.Contains(reason, "Qxe5") || !strings.Contains(reason, "e5") {
		t.Fatalf("log should include both verify failures: %q", reason)
	}
}

func TestCoachPlanLLMChatFailsUsesTemplate(t *testing.T) {
	t.Parallel()
	facts := manualC6Facts(t)
	res, err := plancoach.CoachPlan(context.Background(), coachllm.NewFakeCoachLLM(), facts, plancoach.LevelNudge, plancoach.CoachOpts{Model: "fake-model"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Fallback || res.Attempts != 1 {
		t.Fatalf("%+v", res)
	}
}

func decodeFallbackLog(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	line := bytes.TrimSpace(raw)
	var rec map[string]any
	if err := json.Unmarshal(line, &rec); err != nil {
		t.Fatalf("log decode: %v raw=%q", err, raw)
	}
	if rec["msg"] != "llm fallback" {
		t.Fatalf("msg = %#v", rec["msg"])
	}
	return rec
}