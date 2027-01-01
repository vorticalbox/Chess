package coachsession

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

func playItalianToEightPly(t *testing.T, s *ChessCoachSession) int64 {
	t.Helper()
	ctx := context.Background()
	gen := s.Generation()
	for _, uci := range []string{"e2e4", "g1f3", "f1b5", "b5a4"} {
		res, err := s.PlayMove(ctx, gen, uci)
		if err != nil {
			t.Fatalf("play %s: %v", uci, err)
		}
		gen = res.Status.Generation
	}
	if len(s.history) != 8 {
		t.Fatalf("history len=%d want 8", len(s.history))
	}
	return gen
}

func TestForkPlyIndexZero(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	st, err := s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 0, "from start", nil)
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if st.ForkPly != 0 || st.Game.ActiveBranchID != "fork-1" {
		t.Fatalf("status: fork_ply=%d active=%s", st.ForkPly, st.Game.ActiveBranchID)
	}
	var forkRow coachstore.GameBranch
	for _, b := range st.Branches {
		if b.ID == "fork-1" {
			forkRow = b
			break
		}
	}
	if forkRow.RootMovesUCIJSON != "[]" || forkRow.ForkPly != 0 {
		t.Fatalf("fork row: %+v", forkRow)
	}
	if forkRow.StartFEN != coachstore.StandardStartFEN {
		t.Fatalf("start fen=%q", forkRow.StartFEN)
	}
}

func TestForkRequiresParentBranchID(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	_, err := s.Fork(context.Background(), s.Generation(), "", 0, "x", nil)
	if err != ErrMissingParentBranchID {
		t.Fatalf("err=%v", err)
	}
}

func TestForkFromInspectPlyWhileLiveDiffers(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	if len(s.history) != 8 {
		t.Fatalf("live plies=%d", len(s.history))
	}
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "earlier", nil)
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if st.ForkPly != 4 {
		t.Fatalf("fork_ply=%d", st.ForkPly)
	}
	main, _ := store.LoadGame(context.Background(), st.Game.ID)
	var mainHist string
	for _, b := range main.Branches {
		if b.ID == coachstore.MainBranchID {
			mainHist = b.HistoryJSON
		}
	}
	if mainHist == "" {
		t.Fatal("missing main history")
	}
	var mainMoves []string
	_ = jsonUnmarshalUCI(mainHist, &mainMoves)
	if len(mainMoves) != 8 {
		t.Fatalf("mainline still %d plies, want 8", len(mainMoves))
	}
}

func TestForkFromMutedPrefixWhileSandboxActive(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "sandbox", []string{"b5c4"})
	if err != nil {
		t.Fatalf("fork sandbox: %v", err)
	}
	if st.Game.ActiveBranchID != "fork-1" {
		t.Fatal(st.Game.ActiveBranchID)
	}
	st2, err := s.Fork(context.Background(), st.Generation, coachstore.MainBranchID, 4, "main rooted", nil)
	if err != nil {
		t.Fatalf("muted prefix fork: %v", err)
	}
	var fork2 coachstore.GameBranch
	for _, b := range st2.Branches {
		if b.ID == "fork-2" {
			fork2 = b
		}
	}
	parent := ""
	if fork2.ParentBranchID != nil {
		parent = *fork2.ParentBranchID
	}
	if parent != coachstore.MainBranchID || fork2.ForkPly != 4 {
		t.Fatalf("fork-2 parent=%q fork_ply=%d", parent, fork2.ForkPly)
	}
}

func TestNestedForkFromActiveForkPly(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "parent", []string{"b5c4"})
	if err != nil {
		t.Fatal(err)
	}
	st2, err := s.Fork(context.Background(), st.Generation, "fork-1", 7, "child", nil)
	if err != nil {
		t.Fatalf("nested: %v", err)
	}
	var child coachstore.GameBranch
	for _, b := range st2.Branches {
		if b.ID == "fork-2" {
			child = b
		}
	}
	if child.ParentBranchID == nil || *child.ParentBranchID != "fork-1" {
		t.Fatalf("child parent=%v", child.ParentBranchID)
	}
}

func TestTwentyFirstForkRejected(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	gen := s.Generation()
	for i := 0; i < 20; i++ {
		st, err := s.Fork(ctx, gen, coachstore.MainBranchID, 0, "f", nil)
		if err != nil {
			t.Fatalf("fork %d: %v", i+1, err)
		}
		gen = st.Generation
		_, _ = s.SwitchBranch(ctx, gen, coachstore.MainBranchID)
		gen = s.Generation()
	}
	_, err := s.Fork(ctx, gen, coachstore.MainBranchID, 0, "one too many", nil)
	if err != ErrForkLimit {
		t.Fatalf("err=%v", err)
	}
}

func TestForkPlayPastEndReloadMainHistoryUnchanged(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "fork-reload.db")
	store, err := coachstore.Open(coachstore.Options{Path: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close(context.Background()) })
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6", "d7d5")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gameID := s.loaded.Game.ID
	gen := playItalianToEightPly(t, s)
	mainLen := len(s.history)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "alt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlayMove(context.Background(), st.Generation, "b2b3"); err != nil {
		t.Fatalf("extra fork move: %v", err)
	}
	if len(s.history) <= mainLen {
		t.Fatalf("fork should be longer than main %d vs %d", len(s.history), mainLen)
	}
	s2, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	if s2.loaded.Game.ID != gameID {
		t.Fatalf("game id mismatch")
	}
	loaded, _ := store.LoadGame(context.Background(), gameID)
	for _, b := range loaded.Branches {
		switch b.ID {
		case coachstore.MainBranchID:
			var uci []string
			_ = jsonUnmarshalUCI(b.HistoryJSON, &uci)
			if len(uci) != mainLen {
				t.Fatalf("main history len=%d want %d", len(uci), mainLen)
			}
		case "fork-1":
			var root, hist []string
			_ = jsonUnmarshalUCI(b.RootMovesUCIJSON, &root)
			_ = jsonUnmarshalUCI(b.HistoryJSON, &hist)
			if len(root) != 8 {
				t.Fatalf("root len=%d", len(root))
			}
			if len(hist) < 1 {
				t.Fatalf("fork-only hist=%v", hist)
			}
		}
	}
}

func TestOpponentRepliesInsideActiveForkPersistsForkOnly(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6", "d7d5")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "try", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.PlayMove(context.Background(), st.Generation, "b2b3")
	if err != nil {
		t.Fatalf("human in fork: %v", err)
	}
	loaded, _ := store.LoadGame(context.Background(), res.Status.Game.ID)
	var mainHist, forkHist string
	for _, b := range loaded.Branches {
		if b.ID == coachstore.MainBranchID {
			mainHist = b.HistoryJSON
		}
		if b.ID == "fork-1" {
			forkHist = b.HistoryJSON
		}
	}
	var mainUCI, forkUCI []string
	_ = jsonUnmarshalUCI(mainHist, &mainUCI)
	_ = jsonUnmarshalUCI(forkHist, &forkUCI)
	if len(mainUCI) != 8 {
		t.Fatalf("main unchanged len=%d", len(mainUCI))
	}
	if len(forkUCI) < 2 {
		t.Fatalf("fork should include human+engine: %v", forkUCI)
	}
}

func TestTwoCompetingForksSurviveReload(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "two-forks.db")
	store, err := coachstore.Open(coachstore.Options{Path: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close(context.Background()) })
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gameID := s.loaded.Game.ID
	gen := playItalianToEightPly(t, s)
	stA, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "Try Na5", []string{"b5c4"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.SwitchBranch(context.Background(), stA.Generation, coachstore.MainBranchID)
	stB, err := s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 6, "Try Bd3", []string{"b5d3"})
	if err != nil {
		t.Fatal(err)
	}
	_ = stB
	s2, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.loaded.Branches) < 3 {
		t.Fatalf("branches=%d", len(s2.loaded.Branches))
	}
	loaded, _ := store.LoadGame(context.Background(), gameID)
	st3, err := s2.LoadGame(context.Background(), s2.Generation(), gameID)
	if err != nil {
		t.Fatal(err)
	}
	_ = loaded
	_ = st3
	var forkAHist, forkBHist string
	for _, b := range loaded.Branches {
		if b.Label == "Try Na5" {
			forkAHist = b.HistoryJSON
		}
		if b.Label == "Try Bd3" {
			forkBHist = b.HistoryJSON
		}
	}
	var aMoves, bMoves []string
	_ = jsonUnmarshalUCI(forkAHist, &aMoves)
	_ = jsonUnmarshalUCI(forkBHist, &bMoves)
	if len(aMoves) < 1 || len(bMoves) < 1 || aMoves[0] != "b5c4" || bMoves[0] != "b5d3" {
		t.Fatalf("A=%v B=%v", aMoves, bMoves)
	}
}

func TestDeleteForkCascadesPlansAndSwitchesToMainIfActive(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "plan fork", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckPlan(context.Background(), st.Generation, []string{"b2b3"}, "space"); err != nil {
		t.Fatalf("plan on fork: %v", err)
	}
	beforeGen := s.Generation()
	st2, err := s.DeleteBranch(context.Background(), beforeGen, "fork-1")
	if err != nil {
		t.Fatal(err)
	}
	if st2.Game.ActiveBranchID != coachstore.MainBranchID {
		t.Fatalf("active=%s", st2.Game.ActiveBranchID)
	}
	if st2.Generation != beforeGen+1 {
		t.Fatalf("generation=%d", st2.Generation)
	}
	for _, p := range st2.Plans {
		if p.BranchID == "fork-1" {
			t.Fatalf("plan still on fork: %+v", p)
		}
	}
}

func TestDeleteNestedForkCascadesDescendantsAndPlans(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "A", nil)
	if _, err := s.CheckPlan(context.Background(), st.Generation, []string{"b2b3"}, "on parent"); err != nil {
		t.Fatalf("plan parent: %v", err)
	}
	child, _ := s.Fork(context.Background(), s.Generation(), "fork-1", 8, "A1", nil)
	if _, err := s.CheckPlan(context.Background(), child.Generation, []string{"c2c3"}, "on child"); err != nil {
		t.Fatalf("plan child: %v", err)
	}
	stDel, err := s.DeleteBranch(context.Background(), s.Generation(), "fork-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range stDel.Branches {
		if b.ID == "fork-1" || b.ID == "fork-2" {
			t.Fatalf("branch %s still present", b.ID)
		}
	}
}

func TestCannotDeleteMainBranch(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	_, err := s.DeleteBranch(context.Background(), s.Generation(), coachstore.MainBranchID)
	if err != ErrInvalidBranch {
		t.Fatalf("err=%v", err)
	}
}

func TestStatusForkHistoryUsesGlobalPlyAndPrefix(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "x", []string{"b5c4"})
	if err != nil {
		t.Fatal(err)
	}
	if st.ForkPly != 6 {
		t.Fatalf("fork_ply=%d", st.ForkPly)
	}
	if len(st.MainlinePrefix) != st.ForkPly+1 {
		t.Fatalf("prefix len=%d want %d", len(st.MainlinePrefix), st.ForkPly+1)
	}
	for i, f := range st.History {
		if f.Ply != i {
			t.Fatalf("history[%d].ply=%d", i, f.Ply)
		}
	}
	for _, f := range st.MainlinePrefix {
		if f.Role != "prefix" {
			t.Fatalf("prefix role=%q", f.Role)
		}
	}
	for _, f := range st.MainlinePrefix {
		if f.BranchID != coachstore.MainBranchID {
			t.Fatalf("first-level prefix ply %d branch_id=%q want main", f.Ply, f.BranchID)
		}
	}
}

func TestNestedForkPrefixBranchIDOwnership(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	parent, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "parent", []string{"f1c4"})
	if err != nil {
		t.Fatal(err)
	}
	nested, err := s.Fork(context.Background(), parent.Generation, "fork-1", 5, "nested", nil)
	if err != nil {
		t.Fatal(err)
	}
	var plyFiveBranch string
	for _, f := range nested.History {
		if f.Ply == 5 {
			plyFiveBranch = f.BranchID
		}
	}
	if plyFiveBranch != "fork-1" {
		t.Fatalf("history ply 5 branch_id=%q want fork-1", plyFiveBranch)
	}
	for _, f := range nested.MainlinePrefix {
		if f.Ply == 5 && f.BranchID != "fork-1" {
			t.Fatalf("prefix ply 5 branch_id=%q want fork-1", f.BranchID)
		}
		if f.Ply <= 4 && f.BranchID != coachstore.MainBranchID {
			t.Fatalf("prefix ply %d branch_id=%q want main", f.Ply, f.BranchID)
		}
	}
	fromPrefix, err := s.Fork(context.Background(), nested.Generation, "fork-1", 5, "from parent ply", nil)
	if err != nil {
		t.Fatal(err)
	}
	fenMainPly5, err := s.moveTree.FENAtPly(coachstore.MainBranchID, 5)
	if err != nil {
		t.Fatal(err)
	}
	fenFork1Ply5, err := s.moveTree.FENAtPly("fork-1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if fenMainPly5 == fenFork1Ply5 {
		t.Fatal("test setup: fork-1 ply 5 should differ from mainline ply 5")
	}
	fenFork1Ply6, err := s.moveTree.FENAtPly("fork-1", 6)
	if err != nil {
		t.Fatal(err)
	}
	if fromPrefix.FEN != fenFork1Ply6 {
		t.Fatalf("fork from prefix used wrong parent position: fen=%q want fork-1 ply 6 (after auto-reply)", fromPrefix.FEN)
	}
	var fork3 coachstore.GameBranch
	for _, b := range fromPrefix.Branches {
		if b.ID == "fork-3" {
			fork3 = b
		}
	}
	if fork3.ParentBranchID == nil || *fork3.ParentBranchID != "fork-1" {
		t.Fatalf("fork-3 parent=%v want fork-1", fork3.ParentBranchID)
	}
}

func TestStatusSandboxFinishedDisablesControls(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "x", nil)
	st2, err := s.Resign(context.Background(), st.Generation)
	if err != nil {
		t.Fatal(err)
	}
	if !st2.SandboxFinished || st2.UndoEnabled || st2.CanPlan || st2.CanOfferDraw || st2.CanHint {
		t.Fatalf("controls: finished=%v undo=%v plan=%v draw=%v hint=%v",
			st2.SandboxFinished, st2.UndoEnabled, st2.CanPlan, st2.CanOfferDraw, st2.CanHint)
	}
}

func TestSandboxResignDoesNotCompleteMainline(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	profileBefore, _ := store.GetLearnerProfile(context.Background())
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "x", nil)
	st2, err := s.Resign(context.Background(), st.Generation)
	if err != nil {
		t.Fatal(err)
	}
	if st2.Status != coachstore.GameStatusActive || st2.Result != nil {
		t.Fatalf("main game completed: status=%s result=%v", st2.Status, st2.Result)
	}
	profileAfter, _ := store.GetLearnerProfile(context.Background())
	if profileAfter.EstimatedElo != profileBefore.EstimatedElo {
		t.Fatalf("elo changed %d -> %d", profileBefore.EstimatedElo, profileAfter.EstimatedElo)
	}
	if _, err := s.PlayMove(context.Background(), st2.Generation, "b2b3"); err != ErrSandboxFinished {
		t.Fatalf("move err=%v", err)
	}
	if _, err := s.PlanChat(context.Background(), st2.Generation, st2.FEN, "hi", "", false); err != ErrSandboxFinished {
		t.Fatalf("chat err=%v", err)
	}
	st3, err := s.SwitchBranch(context.Background(), st2.Generation, coachstore.MainBranchID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlayMove(context.Background(), st3.Generation, "a4b3"); err != nil {
		t.Fatalf("mainline move after switch: %v", err)
	}
}

func TestSandboxCheckmateDoesNotUpdateElo(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "d8h4")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	profileBefore, _ := store.GetLearnerProfile(context.Background())
	st, err := s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 0, "fools", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.PlayMove(context.Background(), st.Generation, "f2f3")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlayMove(context.Background(), res.Status.Generation, "g2g4"); err != nil {
		t.Fatal(err)
	}
	if !s.sandboxFinished {
		t.Fatal("sandbox should finish on mate")
	}
	if s.loaded.Game.Status != coachstore.GameStatusActive {
		t.Fatalf("main status=%s", s.loaded.Game.Status)
	}
	profileAfter, _ := store.GetLearnerProfile(context.Background())
	if profileAfter.EstimatedElo != profileBefore.EstimatedElo {
		t.Fatalf("elo changed")
	}
}

func TestBranchSwitchDividerAndContextReset(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	if _, err := s.PlanChat(context.Background(), gen, s.currentPosition().FEN(), "before switch", "", false); err != nil {
		t.Fatalf("chat: %v", err)
	}
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "Try line", []string{"b5c4"})
	st2, err := s.SwitchBranch(context.Background(), st.Generation, coachstore.MainBranchID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, msg := range st2.Chat {
		if msg.Role == "divider" && strings.Contains(msg.Content, "Returned to mainline") {
			found = true
		}
	}
	if !found {
		t.Fatal("missing branch switch divider")
	}
	if len(s.chatCtx.Turns) != 0 {
		t.Fatalf("chat context not cleared: %+v", s.chatCtx.Turns)
	}
}

func TestForkCreateDividerAndContextReset(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	st, err := s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 0, "Line A", []string{"e2e4"})
	if err != nil {
		t.Fatal(err)
	}
	if st.Generation < 2 {
		t.Fatalf("generation=%d", st.Generation)
	}
	found := false
	for _, msg := range st.Chat {
		if msg.Role == "divider" && strings.Contains(msg.Content, `Switched to fork "Line A"`) {
			found = true
		}
	}
	if !found {
		t.Fatal("missing fork divider")
	}
}

func TestDeleteBranchAlwaysBumpsGenerationAndDivider(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "active fork", []string{"b5c4"})
	genA := st.Generation
	stDel, err := s.DeleteBranch(context.Background(), genA, "fork-1")
	if err != nil {
		t.Fatal(err)
	}
	if stDel.Generation != genA+1 {
		t.Fatalf("gen=%d", stDel.Generation)
	}
	if stDel.Game.ActiveBranchID != coachstore.MainBranchID {
		t.Fatal("expected main after deleting active fork")
	}
	stB, _ := s.Fork(context.Background(), stDel.Generation, coachstore.MainBranchID, 4, "inactive", nil)
	genB := stB.Generation
	_, _ = s.SwitchBranch(context.Background(), genB, coachstore.MainBranchID)
	stC, _ := s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 4, "keep", nil)
	stD, err := s.DeleteBranch(context.Background(), stC.Generation, "fork-2")
	if err != nil {
		t.Fatal(err)
	}
	if stD.Generation != stC.Generation+1 {
		t.Fatalf("inactive delete gen")
	}
	if stD.Game.ActiveBranchID != "fork-3" {
		t.Fatalf("board should stay on fork-3, active=%s", stD.Game.ActiveBranchID)
	}
}

func TestPlanHintChatUseActiveForkBranch(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "fork", nil)
	forkFEN := st.FEN
	check, err := s.CheckPlan(context.Background(), st.Generation, []string{"b2b3"}, "space")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlanChat(context.Background(), st.Generation, forkFEN, "fork chat", "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SocraticHint(context.Background(), st.Generation, 1, false, ""); err != nil {
		t.Fatal(err)
	}
	for _, p := range s.loaded.Plans {
		if p.ID == check.PlanID && p.BranchID != "fork-1" {
			t.Fatalf("plan branch=%s", p.BranchID)
		}
	}
	_, _ = s.SwitchBranch(context.Background(), s.Generation(), coachstore.MainBranchID)
	stBack, _ := s.SwitchBranch(context.Background(), s.Generation(), "fork-1")
	if stBack.FEN != forkFEN {
		t.Fatalf("fen mismatch after switch back")
	}
}

func TestSessionExportPGNNestedForksAndPlan(t *testing.T) {
	store := openTestCoachStore(t)
	mainScript := []string{"e7e5", "b8c6", "a7a6", "g8f6"}
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), mainScript...)
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	for _, uci := range []string{"e2e4", "g1f3", "f1b5", "b5a4"} {
		res, err := s.PlayMove(context.Background(), s.Generation(), uci)
		if err != nil {
			t.Fatal(err)
		}
		_ = res
	}
	gen := s.Generation()
	stA, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 6, "Try Na5", []string{"b5c4"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.SwitchBranch(context.Background(), stA.Generation, coachstore.MainBranchID)
	_, err = s.Fork(context.Background(), s.Generation(), coachstore.MainBranchID, 6, "Try Bd3", []string{"b5d3"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.SwitchBranch(context.Background(), s.Generation(), "fork-1")
	_, _ = s.CheckPlan(context.Background(), s.Generation(), []string{"e1g1"}, "tactic")
	pgn, err := s.ExportPGN()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pgn, "Try Na5") || !strings.Contains(pgn, "Try Bd3") {
		t.Fatalf("missing fork labels:\n%s", pgn)
	}
	if _, err := chess.ParsePGN(strings.NewReader(pgn)); err != nil {
		t.Fatalf("parse: %v\n%s", err, pgn)
	}
}

func TestForkUndoPreservesMainlineChatAndMetrics(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6", "f8e7")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	gameID := s.loaded.Game.ID
	if _, err := s.MoveCoach(context.Background(), gen, 7); err != nil {
		t.Fatalf("mainline coach ply 7: %v", err)
	}
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "try d4", nil)
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	res, err := s.PlayMove(context.Background(), st.Generation, "d2d4")
	if err != nil {
		t.Fatalf("fork move: %v", err)
	}
	if _, err := s.Undo(context.Background(), res.Status.Generation); err != nil {
		t.Fatalf("fork undo: %v", err)
	}
	stMain, err := s.SwitchBranch(context.Background(), s.Generation(), coachstore.MainBranchID)
	if err != nil {
		t.Fatalf("switch main: %v", err)
	}
	if len(stMain.History)-1 != 8 {
		t.Fatalf("mainline history end ply=%d want 8", len(stMain.History)-1)
	}

	msgs, err := store.ListChatMessages(context.Background(), gameID)
	if err != nil {
		t.Fatalf("list chat: %v", err)
	}
	var mainPly7 int
	for _, msg := range msgs {
		if msg.BranchID == coachstore.MainBranchID && msg.PlyIndex == 7 && msg.Role == "coach" {
			mainPly7++
		}
	}
	if mainPly7 == 0 {
		t.Fatalf("mainline ply 7 coach missing after fork undo: %+v", msgs)
	}

	kind := coachstore.MetricKindMoveGrade
	metrics, err := store.ListCoachingMetrics(context.Background(), gameID, &kind)
	if err != nil {
		t.Fatalf("list metrics: %v", err)
	}
	var mainGrade7 bool
	for _, m := range metrics {
		if m.BranchID == coachstore.MainBranchID && m.Ply != nil && *m.Ply == 7 {
			mainGrade7 = true
		}
	}
	if !mainGrade7 {
		t.Fatalf("mainline ply 7 grade missing after fork undo: %+v", metrics)
	}
}

func TestForkGradeDoesNotOverwriteMainlineCard(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := playItalianToEightPly(t, s)
	_, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "Bc4", []string{"f1c4"})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	stMain, err := s.SwitchBranch(context.Background(), s.Generation(), coachstore.MainBranchID)
	if err != nil {
		t.Fatalf("switch main: %v", err)
	}
	var ply5SAN string
	for _, c := range stMain.CoachingCards {
		if c.PlyIndex == 5 {
			ply5SAN = c.PlayedSAN
			break
		}
	}
	if ply5SAN != "Bb5" {
		t.Fatalf("mainline ply 5 card SAN=%q want Bb5", ply5SAN)
	}
}

func TestMoveCoachMainlineAfterForkPlay(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	gen := playItalianToEightPly(t, s)
	_, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "Bc4", []string{"f1c4"})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	stMain, err := s.SwitchBranch(context.Background(), s.Generation(), coachstore.MainBranchID)
	if err != nil {
		t.Fatalf("switch main: %v", err)
	}
	card, err := s.MoveCoach(context.Background(), stMain.Generation, 5)
	if err != nil {
		t.Fatalf("MoveCoach mainline ply 5: %v", err)
	}
	if card.PlayedSAN != "Bb5" {
		t.Fatalf("coach card SAN=%q want Bb5", card.PlayedSAN)
	}
}

func TestMoveCoachOnForkPly(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 4, "Bc4", nil)
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	res, err := s.PlayMove(context.Background(), st.Generation, "f1c4")
	if err != nil {
		t.Fatalf("fork human move: %v", err)
	}
	card, err := s.MoveCoach(context.Background(), res.Status.Generation, 5)
	if err != nil {
		t.Fatalf("MoveCoach fork ply 5: %v", err)
	}
	if card.PlayedSAN != "Bc4" {
		t.Fatalf("fork coach card SAN=%q want Bc4", card.PlayedSAN)
	}
}

func TestForkFromOpponentTurnAutoPlaysEngineReply(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "d7d5", "d7d5")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	gen := s.Generation()
	res, err := s.PlayMove(ctx, gen, "e2e4")
	if err != nil {
		t.Fatalf("e4: %v", err)
	}
	if len(res.Status.History) != 3 {
		t.Fatalf("mainline frames=%d want 3 (start e4 d5)", len(res.Status.History))
	}
	mainBefore, _ := store.LoadGame(ctx, res.Status.Game.ID)
	var mainHistBefore string
	for _, b := range mainBefore.Branches {
		if b.ID == coachstore.MainBranchID {
			mainHistBefore = b.HistoryJSON
		}
	}

	st, err := s.Fork(ctx, res.Status.Generation, coachstore.MainBranchID, 1, "after e4", nil)
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	pos, err := chess.ParseFEN(st.FEN)
	if err != nil {
		t.Fatalf("fen: %v", err)
	}
	if pos.Turn() != chess.White {
		t.Fatalf("after fork want white to move, fen=%s", st.FEN)
	}
	if !st.CanHint || !st.CanPlan || len(st.LegalMoves) == 0 {
		t.Fatalf("fork should be playable: hint=%v plan=%v legal=%d", st.CanHint, st.CanPlan, len(st.LegalMoves))
	}
	if len(st.History) != 3 {
		t.Fatalf("fork history frames=%d want 3 (e4 d5)", len(st.History))
	}

	loaded, _ := store.LoadGame(ctx, st.Game.ID)
	var mainHistAfter string
	for _, b := range loaded.Branches {
		if b.ID == coachstore.MainBranchID {
			mainHistAfter = b.HistoryJSON
		}
	}
	if mainHistAfter != mainHistBefore {
		t.Fatalf("mainline mutated: before=%s after=%s", mainHistBefore, mainHistAfter)
	}
}

func TestSwitchBackToForkDoesNotDoubleOpponentReply(t *testing.T) {
	store := openTestCoachStore(t)
	inner := newScriptedOpponent(engine.NewFakeOpponentEngine(), "d7d5", "d7d5")
	rec := newRecordingOpponent(inner)
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), rec, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatal(err)
	}
	rec.reset()
	stFork, err := s.Fork(ctx, res.Status.Generation, coachstore.MainBranchID, 1, "line", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.playCalls) != 1 {
		t.Fatalf("fork auto-reply play calls=%d want 1", len(rec.playCalls))
	}
	forkID := stFork.Game.ActiveBranchID
	_, _ = s.SwitchBranch(ctx, stFork.Generation, coachstore.MainBranchID)
	rec.reset()
	stBack, err := s.SwitchBranch(ctx, s.Generation(), forkID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.playCalls) != 0 {
		t.Fatalf("switch back should not replay engine, calls=%d", len(rec.playCalls))
	}
	pos, _ := chess.ParseFEN(stBack.FEN)
	if pos.Turn() != chess.White {
		t.Fatalf("want white to move after switch back")
	}
}

func TestUndoDisabledAtEmptyForkRoot(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, err := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "empty root", nil)
	if err != nil {
		t.Fatal(err)
	}
	if st.UndoEnabled {
		t.Fatalf("undo should be off at fork root with no post-fork moves, history=%d fork_ply=%d", len(s.history), st.ForkPly)
	}
	_, err = s.Undo(context.Background(), st.Generation)
	if err == nil {
		t.Fatal("expected undo error at empty fork root")
	}
}

func TestHumanMoveAfterForkFromOpponentTurn(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "d7d5", "d7d5", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.Fork(ctx, res.Status.Generation, coachstore.MainBranchID, 1, "try", nil)
	if err != nil {
		t.Fatal(err)
	}
	moveRes, err := s.PlayMove(ctx, st.Generation, "g1f3")
	if err != nil {
		t.Fatalf("human after fork: %v", err)
	}
	if len(moveRes.Status.History) < 4 {
		t.Fatalf("history too short: %d", len(moveRes.Status.History))
	}
}

func TestUndoForkBoundary(t *testing.T) {
	store := openTestCoachStore(t)
	opp := newScriptedOpponent(engine.NewFakeOpponentEngine(), "e7e5", "b8c6", "a7a6", "g8f6")
	s, err := NewChessCoachSession(engine.NewFakeAnalysisEngine(), opp, store, coachllm.NewFakeCoachLLM())
	if err != nil {
		t.Fatal(err)
	}
	gen := playItalianToEightPly(t, s)
	st, _ := s.Fork(context.Background(), gen, coachstore.MainBranchID, 8, "x", nil)
	res, err := s.PlayMove(context.Background(), st.Generation, "b2b3")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Undo(context.Background(), res.Status.Generation)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(s.history) != 8 {
		t.Fatalf("history should clamp at fork ply 8, got %d", len(s.history))
	}
}

func jsonUnmarshalUCI(raw string, out *[]string) error {
	if raw == "" || raw == "null" {
		*out = nil
		return nil
	}
	return json.Unmarshal([]byte(raw), out)
}