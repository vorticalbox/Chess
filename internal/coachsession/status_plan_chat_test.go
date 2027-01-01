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