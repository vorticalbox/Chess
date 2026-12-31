package coachllm

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestLogFallback_truncation(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	LogFallbackUsage(logger, "play", "qwen3:8b", "truncated: DoneReason=length", 128, 64)

	rec := decodeSlogJSON(t, buf.Bytes())
	assertWarnLevel(t, rec)
	assertSlogString(t, rec, "mode", "play")
	assertSlogString(t, rec, "model", "qwen3:8b")
	assertSlogString(t, rec, "reason", "truncated: DoneReason=length")
	assertSlogNumber(t, rec, "eval_count", 128)
	assertSlogNumber(t, rec, "prompt_eval_count", 64)
}

func TestLogFallback_empty(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	LogFallbackUsage(logger, "hint", "o3-mini", "empty stripped reply", 12, 40)

	rec := decodeSlogJSON(t, buf.Bytes())
	assertWarnLevel(t, rec)
	assertSlogString(t, rec, "mode", "hint")
	assertSlogString(t, rec, "model", "o3-mini")
	assertSlogString(t, rec, "reason", "empty stripped reply")
	assertSlogNumber(t, rec, "eval_count", 12)
	assertSlogNumber(t, rec, "prompt_eval_count", 40)
}

func TestLogFallback_verificationErrors(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	reason := strings.Join([]string{"leaked best move Nf3", "mentioned square e4"}, "; ")
	LogFallback(logger, "plan", "gpt-4o-mini", reason)

	rec := decodeSlogJSON(t, buf.Bytes())
	assertWarnLevel(t, rec)
	assertSlogString(t, rec, "mode", "plan")
	assertSlogString(t, rec, "model", "gpt-4o-mini")
	assertSlogString(t, rec, "reason", reason)
}

func TestLogFallback_basic(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	LogFallback(logger, "chat", "claude-sonnet-4-6", "provider timeout")

	rec := decodeSlogJSON(t, buf.Bytes())
	assertWarnLevel(t, rec)
	assertSlogString(t, rec, "mode", "chat")
	assertSlogString(t, rec, "model", "claude-sonnet-4-6")
	assertSlogString(t, rec, "reason", "provider timeout")
}

func TestFallbackResult_jsonTags(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(FallbackResult{Fallback: true, FallbackReason: "verification failed"})
	if err != nil {
		t.Fatalf("marshal FallbackResult: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal FallbackResult: %v", err)
	}
	if payload["fallback"] != true {
		t.Fatalf("fallback = %#v, want true", payload["fallback"])
	}
	if payload["fallback_reason"] != "verification failed" {
		t.Fatalf("fallback_reason = %#v, want verification failed", payload["fallback_reason"])
	}
	if _, ok := payload["Fallback"]; ok {
		t.Fatal("JSON used Go field name Fallback; want fallback")
	}
	if _, ok := payload["FallbackReason"]; ok {
		t.Fatal("JSON used Go field name FallbackReason; want fallback_reason")
	}

	raw, err = json.Marshal(FallbackResult{Fallback: false, FallbackReason: ""})
	if err != nil {
		t.Fatalf("marshal success FallbackResult: %v", err)
	}
	payload = map[string]any{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal success FallbackResult: %v", err)
	}
	if payload["fallback"] != false {
		t.Fatalf("success fallback = %#v, want false", payload["fallback"])
	}
	if payload["fallback_reason"] != "" {
		t.Fatalf("success fallback_reason = %#v, want empty", payload["fallback_reason"])
	}
}

func decodeSlogJSON(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	line := bytes.TrimSpace(raw)
	if len(line) == 0 {
		t.Fatal("slog output is empty")
	}
	var rec map[string]any
	if err := json.Unmarshal(line, &rec); err != nil {
		t.Fatalf("decode slog JSON %q: %v", raw, err)
	}
	return rec
}

func assertWarnLevel(t *testing.T, rec map[string]any) {
	t.Helper()
	level, _ := rec["level"].(string)
	if !strings.EqualFold(level, "WARN") {
		t.Fatalf("level = %#v, want WARN", rec["level"])
	}
}

func assertSlogString(t *testing.T, rec map[string]any, key, want string) {
	t.Helper()
	got, ok := rec[key].(string)
	if !ok {
		t.Fatalf("%s missing or not a string: %#v", key, rec[key])
	}
	if got != want {
		t.Fatalf("%s = %q, want %q", key, got, want)
	}
}

func assertSlogNumber(t *testing.T, rec map[string]any, key string, want float64) {
	t.Helper()
	got, ok := rec[key].(float64)
	if !ok {
		t.Fatalf("%s missing or not a number: %#v", key, rec[key])
	}
	if got != want {
		t.Fatalf("%s = %v, want %v", key, got, want)
	}
}
