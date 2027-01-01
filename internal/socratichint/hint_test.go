package socratichint_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/socratichint"
)

func TestGenerateSocraticHint_offlineModel(t *testing.T) {
	t.Parallel()
	eng := engine.NewFakeAnalysisEngine()
	defer eng.Close()
	pos, _ := chess.ParseFEN(fixtureFEN3)
	res, err := socratichint.GenerateSocraticHint(context.Background(), eng, coachllm.NewFakeCoachLLM(), pos, nil, socratichint.HintOpts{
		Level: socratichint.Level1,
		Model: "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Fallback || res.FallbackReason == "" {
		t.Fatalf("want fallback, got %+v", res)
	}
	if res.Attempts != 1 {
		t.Fatalf("attempts %d", res.Attempts)
	}
	if errs := socratichint.VerifySocraticHint(mustCompute(t, eng, pos), pos, res.Content); len(errs) > 0 {
		t.Fatalf("template failed verify: %v", errs)
	}
}

func TestGenerateSocraticHint_retryThenFallbackBothReasonsLogged(t *testing.T) {
	t.Parallel()
	eng := engine.NewFakeAnalysisEngine()
	defer eng.Close()
	pos, _ := chess.ParseFEN(fixtureFEN3)
	data := mustCompute(t, eng, pos)
	leak := "Think about moving your queen to e5."
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{Content: leak}, nil
	}
	res, err := socratichint.GenerateSocraticHint(context.Background(), eng, llm, pos, nil, socratichint.HintOpts{
		Level:  socratichint.Level2,
		Model:  "fake",
		Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Fallback || res.Attempts != 2 {
		t.Fatalf("result %+v", res)
	}
	if !strings.Contains(res.FallbackReason, "attempt1:") || !strings.Contains(res.FallbackReason, "attempt2:") {
		t.Fatalf("fallback_reason %q missing attempt labels", res.FallbackReason)
	}
	rec := decodeLog(t, buf.Bytes())
	reason, _ := rec["reason"].(string)
	if !strings.Contains(reason, "attempt1:") || !strings.Contains(reason, "attempt2:") {
		t.Fatalf("log reason %q", reason)
	}
	if errs := socratichint.VerifySocraticHint(data, pos, res.Content); len(errs) > 0 {
		t.Fatalf("template leak: %v", errs)
	}
}

func mustCompute(t *testing.T, eng engine.AnalysisEngine, pos *chess.Position) socratichint.HintData {
	t.Helper()
	data, err := socratichint.ComputeSocraticHintData(context.Background(), eng, pos, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func decodeLog(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	line := bytes.TrimSpace(raw)
	if len(line) == 0 {
		t.Fatal("empty log")
	}
	var rec map[string]any
	if err := json.Unmarshal(line, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}