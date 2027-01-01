package coachsession

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

func TestStatusJSONUsesEmptyArraysNotNull(t *testing.T) {
	store := openTestCoachStore(t)
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatalf("session: %v", err)
	}

	s.mu.Lock()
	s.modelNames = nil
	s.loaded.Branches = nil
	s.loaded.Plans = nil
	s.loaded.Chat = nil
	st, err := s.statusSnapshot(context.Background())
	s.mu.Unlock()
	if err != nil {
		t.Fatalf("statusSnapshot: %v", err)
	}

	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal status: %v", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal doc: %v", err)
	}

	for _, key := range []string{
		"models", "history", "coaching_cards", "branches", "plans", "chat", "levels", "mainline_prefix",
	} {
		requireJSONArrayField(t, string(raw), doc[key], key)
	}
	var material map[string]json.RawMessage
	if err := json.Unmarshal(doc["material"], &material); err != nil {
		t.Fatalf("material: %v", err)
	}
	requireJSONArrayField(t, string(raw), material["white_captured"], "material.white_captured")
	requireJSONArrayField(t, string(raw), material["black_captured"], "material.black_captured")

	var history []map[string]json.RawMessage
	if err := json.Unmarshal(doc["history"], &history); err != nil {
		t.Fatalf("history frames: %v", err)
	}
	if len(history) == 0 {
		t.Fatal("expected at least start frame in history")
	}
	var frameMat map[string]json.RawMessage
	if err := json.Unmarshal(history[0]["material"], &frameMat); err != nil {
		t.Fatalf("frame material: %v", err)
	}
	requireJSONArrayField(t, string(raw), frameMat["white_captured"], "history[0].material.white_captured")
	requireJSONArrayField(t, string(raw), frameMat["black_captured"], "history[0].material.black_captured")
}

func TestStatusJSONIncludesAllowAnswer(t *testing.T) {
	store := openTestCoachStore(t)
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), engine.NewFakeOpponentEngine(), store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if st.AllowAnswer {
		t.Fatal("expected allow_answer false initially")
	}
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"allow_answer":false`) {
		t.Fatalf("missing allow_answer in status JSON: %s", raw)
	}
}

func TestMaterialSnapshotStartingPositionJSONArrays(t *testing.T) {
	mat, err := engine.MaterialSnapshot(coachstore.StandardStartFEN)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(materialJSON(mat, true))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	body := string(raw)
	if strings.Contains(body, `"white_captured":null`) || strings.Contains(body, `"black_captured":null`) {
		t.Fatalf("material JSON must not contain null captured lists: %s", body)
	}
}

func requireJSONArrayField(t *testing.T, full string, field json.RawMessage, label string) {
	t.Helper()
	if len(field) == 0 {
		t.Fatalf("%s missing in status JSON:\n%s", label, full)
	}
	if string(field) == "null" {
		t.Fatalf("%s = null, want [] in status JSON:\n%s", label, full)
	}
	if field[0] != '[' {
		t.Fatalf("%s = %s, want JSON array in:\n%s", label, field, full)
	}
}
