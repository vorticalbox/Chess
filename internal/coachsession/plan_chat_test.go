package coachsession

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/planchat"
)

const planChatC6FEN = "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"

func TestPlayMovePersistsPositionDivider(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	found := false
	for _, msg := range res.Status.Chat {
		if msg.Role == "divider" && msg.Content == positionDividerContent {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected divider after play move")
	}
}

func TestSetLevelDoesNotPersistDivider(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	_, _ = s.PlanChat(ctx, s.Generation(), mustLiveFEN(t, s), "Why is development important?", "", false)
	before := chatDividerCount(t, s)
	_, err := s.SetLevel(ctx, s.Generation(), "intermediate")
	if err != nil {
		t.Fatalf("set level: %v", err)
	}
	if chatDividerCount(t, s) != before {
		t.Fatal("set level must not add divider")
	}
}

func TestPlanChatPersistsUserAndCoachForAmbiguous(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	fen := mustLiveFEN(t, s)
	res, err := s.PlanChat(ctx, s.Generation(), fen, "What if I push a pawn?", "", false)
	if err != nil {
		t.Fatalf("plan chat: %v", err)
	}
	if res.Content != planchat.RenderAmbiguousTemplate() {
		t.Fatalf("content = %q", res.Content)
	}
	st, _ := s.Status(ctx)
	var users, coaches int
	for _, msg := range st.Chat {
		if msg.Role == "user" && strings.Contains(msg.Content, "push a pawn") {
			users++
		}
		if msg.Role == "coach" && msg.UIActionsJSON == `{"kind":"plan_chat"}` {
			coaches++
		}
	}
	if users != 1 || coaches != 1 {
		t.Fatalf("user=%d coach=%d chat=%+v", users, coaches, st.Chat)
	}
}

func TestPlanChatRollsBackUserRowWhenStaleAfterLLM(t *testing.T) {
	store := openTestCoachStore(t)
	block := make(chan struct{})
	chatEntered := make(chan struct{})
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		close(chatEntered)
		<-block
		return coachllm.ChatResponse{Content: "Consider piece activity and king safety."}, nil
	}
	s := newTestSession(t, store, llm)
	ctx := context.Background()
	const userText = "Why should I develop pieces here?"
	gen := s.Generation()
	fen := mustLiveFEN(t, s)
	gameID := mustGameID(t, s)

	var wg sync.WaitGroup
	var planErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, planErr = s.PlanChat(ctx, gen, fen, userText, "", false)
	}()

	select {
	case <-chatEntered:
	case <-time.After(5 * time.Second):
		close(block)
		t.Fatal("timed out waiting for plan chat LLM")
	}

	if _, err := s.SetLevel(ctx, s.Generation(), "intermediate"); err != nil {
		close(block)
		t.Fatalf("set level: %v", err)
	}
	close(block)
	wg.Wait()

	if planErr != ErrStaleGeneration {
		t.Fatalf("plan chat err = %v want ErrStaleGeneration", planErr)
	}
	msgs, err := store.ListChatMessages(ctx, gameID)
	if err != nil {
		t.Fatalf("list chat: %v", err)
	}
	for _, msg := range msgs {
		if msg.Role == "user" && strings.Contains(msg.Content, userText) {
			t.Fatalf("orphan user plan-chat row persisted: %+v", msg)
		}
	}
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	for _, msg := range st.Chat {
		if msg.Role == "user" && strings.Contains(msg.Content, userText) {
			t.Fatalf("orphan user message in status.chat: %+v", msg)
		}
	}
	s.mu.Lock()
	for _, turn := range s.chatCtx.Turns {
		if turn.Role == "user" && strings.Contains(turn.Content, userText) {
			s.mu.Unlock()
			t.Fatalf("orphan user turn in chatContext: %+v", turn)
		}
	}
	s.mu.Unlock()
}

func TestPlanChatFenMismatch(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	_, err := s.PlanChat(context.Background(), s.Generation(), "invalid-fen", "hello", "", false)
	if err != ErrMismatchedFEN {
		t.Fatalf("err = %v want ErrMismatchedFEN", err)
	}
	msgs, _ := store.ListChatMessages(context.Background(), mustGameID(t, s))
	if len(msgs) != 0 {
		t.Fatalf("expected no persisted chat on fen mismatch, got %d", len(msgs))
	}
}

func TestPlanChatLineDoesNotPersistPlanBranch(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	seedSessionAtC6(t, s)
	ctx := context.Background()
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	planCount := len(st.Plans)
	fen := st.FEN
	_, err = s.PlanChat(ctx, st.Generation, fen, "What about Qxe5 instead?", "", false)
	if err != nil {
		t.Fatalf("plan chat line: %v", err)
	}
	after, _ := s.Status(ctx)
	if len(after.Plans) != planCount {
		t.Fatalf("plans length %d -> %d", planCount, len(after.Plans))
	}
	if after.FEN != fen {
		t.Fatalf("fen changed %q -> %q", fen, after.FEN)
	}
}

func TestSeedChatContextFromLoadedExcludesPlanCoach(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	s.mu.Lock()
	s.loaded.Chat = []coachstore.ChatMessage{
		{Role: "user", Content: "u1", BranchID: coachstore.MainBranchID, FEN: coachstore.StandardStartFEN},
		{Role: "coach", Content: "pc", BranchID: coachstore.MainBranchID, FEN: coachstore.StandardStartFEN, UIActionsJSON: `{"kind":"plan_coach"}`},
		{Role: "user", Content: "u2", BranchID: coachstore.MainBranchID, FEN: coachstore.StandardStartFEN},
		{Role: "coach", Content: "chat", BranchID: coachstore.MainBranchID, FEN: coachstore.StandardStartFEN, UIActionsJSON: `{"kind":"plan_chat"}`},
	}
	s.seedChatContextFromLoaded()
	turns := len(s.chatCtx.Turns)
	s.mu.Unlock()
	if turns != 3 {
		t.Fatalf("expected 3 LLM turns (u1, u2, plan_chat coach; plan_coach skipped), got %d", turns)
	}
}

func TestCheckPlanPersistsStartFENAsAnchorNotBranchRoot(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	st := res.Status
	check, err := s.CheckPlan(ctx, st.Generation, []string{"g1f3"}, "")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if check.StartFEN != st.FEN {
		t.Fatalf("check start_fen %q != live %q", check.StartFEN, st.FEN)
	}
	branchRoot := coachstore.StandardStartFEN
	if check.StartFEN == branchRoot {
		t.Fatal("anchor start_fen must not equal branch-root after a move")
	}
	plans, err := store.ListPlanBranches(ctx, st.Game.ID, nil)
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("plans len = %d", len(plans))
	}
	if plans[0].StartFEN != check.StartFEN {
		t.Fatalf("stored start_fen %q != %q", plans[0].StartFEN, check.StartFEN)
	}
}

func seedSessionAtC6(t *testing.T, s *ChessCoachSession) {
	t.Helper()
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "g8f6", "d2d4", "e5d4", "e4e5"}
	s.mu.Lock()
	branch := activeBranch(s.loaded)
	branch.StartFEN = coachstore.StandardStartFEN
	s.history = append([]string(nil), moves...)
	game, err := buildChessGame(branch.StartFEN, s.history)
	if err != nil {
		s.mu.Unlock()
		t.Fatalf("build game: %v", err)
	}
	s.chessGame = game
	s.mu.Unlock()
}

func chatDividerCount(t *testing.T, s *ChessCoachSession) int {
	t.Helper()
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	n := 0
	for _, msg := range st.Chat {
		if msg.Role == "divider" {
			n++
		}
	}
	return n
}

func mustLiveFEN(t *testing.T, s *ChessCoachSession) string {
	t.Helper()
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	return st.FEN
}

func mustGameID(t *testing.T, s *ChessCoachSession) string {
	t.Helper()
	st, err := s.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	return st.Game.ID
}

type c6Qxe5BestAnalysis struct {
	engine.AnalysisEngine
}

func (a *c6Qxe5BestAnalysis) TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]engine.EngineLine, error) {
	if pos != nil && strings.Contains(pos.FEN(), "2Q1P3/2P5") {
		if k <= 0 {
			k = 1
		}
		return []engine.EngineLine{{
			PV:  []string{"d8e5"},
			SAN: []string{"Qxe5"},
		}}, nil
	}
	return a.AnalysisEngine.TopMoves(ctx, pos, k, nodes)
}

func TestPlanChatStripsLeakingVisualsWithoutSavedPlan(t *testing.T) {
	store := openTestCoachStore(t)
	llm := coachllm.NewFakeCoachLLM()
	llm.ChatFn = func(ctx context.Context, req coachllm.ChatRequest) (coachllm.ChatResponse, error) {
		return coachllm.ChatResponse{
			ToolCalls: []coachllm.ToolCall{
				{
					Name:      coachuitools.ToolDrawArrows,
					Arguments: []byte(`{"arrows":[{"from":"e7","to":"e5","role":"focus"}]}`),
				},
				{
					Name:      coachuitools.ToolShowLine,
					Arguments: []byte(`{"moves":["Qxe5"],"label":"Best"}`),
				},
			},
		}, nil
	}
	ana := &c6Qxe5BestAnalysis{AnalysisEngine: engine.NewFakeAnalysisEngine()}
	s, err := NewChessCoachSession(ana, engine.NewFakeOpponentEngine(), store, llm)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	if err := s.opponent.Configure(context.Background(), mustPreset(t, "beginner")); err != nil {
		t.Fatalf("configure: %v", err)
	}
	seedSessionAtC6(t, s)
	ctx := context.Background()
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	res, err := s.PlanChat(ctx, st.Generation, st.FEN, "I played c6 to kick the queen and keep my pawns solid", "", false)
	if err != nil {
		t.Fatalf("plan chat: %v", err)
	}
	if res.Fallback {
		t.Fatalf("unexpected fallback: %+v", res)
	}
	uiJSON, err := json.Marshal(res.UIActions)
	if err != nil {
		t.Fatal(err)
	}
	raw := string(uiJSON)
	if strings.Contains(raw, `"e7"`) && strings.Contains(raw, `"e5"`) {
		t.Fatalf("leaking best-move arrow should be stripped, got %s", raw)
	}
	if strings.Contains(strings.ToLower(raw), "qxe5") {
		t.Fatalf("leaking show_line Qxe5 should be stripped, got %s", raw)
	}
}

func TestUndoPersistsDivider(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	_, err = s.Undo(ctx, res.Status.Generation)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	st, _ := s.Status(ctx)
	dividers := 0
	for _, msg := range st.Chat {
		if msg.Role == "divider" {
			dividers++
		}
	}
	if dividers < 1 {
		t.Fatalf("expected post-undo divider, got %d", dividers)
	}
	for _, msg := range st.Chat {
		if msg.Role == "divider" && msg.Content != positionDividerContent {
			t.Fatalf("unexpected divider: %+v", msg)
		}
	}
}
