package coachsession

import (
	"testing"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
)

func TestMergeCoachCardsSkipsDividerUserAndPlanChat(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	s.mu.Lock()
	s.loaded.Chat = []coachstore.ChatMessage{
		{Role: "user", Content: "hello", PlyIndex: 1},
		{Role: "divider", Content: positionDividerContent, PlyIndex: 2},
		{Role: "coach", Content: "plan chat", PlyIndex: 1, UIActionsJSON: `{"kind":"plan_chat"}`},
		{Role: "coach", Content: "move coach", PlyIndex: 1, UIActionsJSON: `[]`},
	}
	cards := s.mergeCoachCards()
	s.mu.Unlock()
	if len(cards) != 1 {
		t.Fatalf("expected one card from move coach only, got %d: %+v", len(cards), cards)
	}
	if cards[0].Content != "move coach" {
		t.Fatalf("card content = %q", cards[0].Content)
	}
}

func TestMergeCoachCardsSkipsPlanChatWithVisualActions(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	s.mu.Lock()
	s.loaded.Chat = []coachstore.ChatMessage{
		{Role: "coach", Content: "annotated plan chat", PlyIndex: 3, UIActionsJSON: `{"kind":"plan_chat","visual_actions":[{"type":"highlight_squares","squares":["h3","g4"]}]}`},
		{Role: "coach", Content: "graded move", PlyIndex: 3, UIActionsJSON: `[]`},
	}
	cards := s.mergeCoachCards()
	s.mu.Unlock()
	if len(cards) != 1 || cards[0].Content != "graded move" {
		t.Fatalf("plan_chat visual row must not become move-coach card: %+v", cards)
	}
}

func TestMergeCoachCardsSkipsLegacyVisualArray(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	s.mu.Lock()
	s.loaded.Chat = []coachstore.ChatMessage{
		{Role: "coach", Content: "legacy visuals", PlyIndex: 2, UIActionsJSON: `[{"type":"highlight_squares","squares":["e4"]}]`},
		{Role: "coach", Content: "real coach", PlyIndex: 2, UIActionsJSON: `[]`},
	}
	cards := s.mergeCoachCards()
	s.mu.Unlock()
	if len(cards) != 1 || cards[0].Content != "real coach" {
		t.Fatalf("legacy array must not merge into move-coach: %+v", cards)
	}
}