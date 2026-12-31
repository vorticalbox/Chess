package coachstore

import (
	"testing"
)

func TestDeleteForkCascadesPlansAndChat(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{
		ID:         "cascade-game",
		HumanColor: "white",
		LevelKey:   "casual",
	}, "")

	forkA := GameBranch{
		GameID:           "cascade-game",
		ID:               "fork-a",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          1,
		Label:            "Fork A",
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["e2e4"]`,
		HistoryJSON:      `["e2e4"]`,
	}
	forkB := GameBranch{
		GameID:           "cascade-game",
		ID:               "fork-b",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          2,
		Label:            "Fork B",
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["d2d4"]`,
		HistoryJSON:      `["d2d4"]`,
	}
	if err := store.UpsertGameBranch(ctx, &forkA); err != nil {
		t.Fatalf("upsert fork-a: %v", err)
	}
	if err := store.UpsertGameBranch(ctx, &forkB); err != nil {
		t.Fatalf("upsert fork-b: %v", err)
	}

	plans := []PlanBranch{
		{ID: "plan-main", GameID: "cascade-game", BranchID: MainBranchID, PlyIndex: 0, StartFEN: StandardStartFEN, MovesUCIJSON: "[]", MovesSANJSON: "[]", Holds: 1, ResultJSON: "{}", CreatedAt: "2026-04-01T10:00:00Z"},
		{ID: "plan-a", GameID: "cascade-game", BranchID: "fork-a", PlyIndex: 1, StartFEN: StandardStartFEN, MovesUCIJSON: "[]", MovesSANJSON: "[]", Holds: 1, ResultJSON: "{}", CreatedAt: "2026-04-01T10:01:00Z"},
		{ID: "plan-b", GameID: "cascade-game", BranchID: "fork-b", PlyIndex: 2, StartFEN: StandardStartFEN, MovesUCIJSON: "[]", MovesSANJSON: "[]", Holds: 0, ResultJSON: "{}", CreatedAt: "2026-04-01T10:02:00Z"},
	}
	for i := range plans {
		if err := store.SavePlanBranch(ctx, &plans[i]); err != nil {
			t.Fatalf("SavePlanBranch(%s): %v", plans[i].ID, err)
		}
	}

	chats := []ChatMessage{
		{GameID: "cascade-game", BranchID: MainBranchID, FEN: StandardStartFEN, Role: "user", Content: "main chat", CreatedAt: "2026-04-01T10:03:00Z"},
		{GameID: "cascade-game", BranchID: "fork-a", FEN: StandardStartFEN, Role: "coach", Content: "fork a chat", CreatedAt: "2026-04-01T10:04:00Z"},
		{GameID: "cascade-game", BranchID: "fork-b", FEN: StandardStartFEN, Role: "user", Content: "fork b chat", CreatedAt: "2026-04-01T10:05:00Z"},
	}
	for i := range chats {
		if err := store.AppendChatMessage(ctx, &chats[i]); err != nil {
			t.Fatalf("AppendChatMessage(%s): %v", chats[i].Content, err)
		}
	}

	if err := store.DeleteGameBranch(ctx, "cascade-game", MainBranchID); err == nil {
		t.Fatal("DeleteGameBranch(main) succeeded, want error")
	}

	if err := store.DeleteGameBranch(ctx, "cascade-game", "fork-a"); err != nil {
		t.Fatalf("DeleteGameBranch(fork-a): %v", err)
	}

	branches, err := store.ListGameBranches(ctx, "cascade-game")
	if err != nil {
		t.Fatalf("ListGameBranches: %v", err)
	}
	if len(branches) != 2 {
		t.Fatalf("remaining branches = %d, want 2", len(branches))
	}
	findBranch(t, branches, MainBranchID)
	findBranch(t, branches, "fork-b")
	for _, branch := range branches {
		if branch.ID == "fork-a" {
			t.Fatal("fork-a still present after delete")
		}
	}

	remainingPlans, err := store.ListPlanBranches(ctx, "cascade-game", nil)
	if err != nil {
		t.Fatalf("ListPlanBranches: %v", err)
	}
	if len(remainingPlans) != 2 {
		t.Fatalf("remaining plans = %d, want 2", len(remainingPlans))
	}
	gotPlanIDs := map[string]bool{}
	for _, plan := range remainingPlans {
		gotPlanIDs[plan.ID] = true
		if plan.BranchID == "fork-a" {
			t.Fatal("fork-a plan survived cascade delete")
		}
	}
	if !gotPlanIDs["plan-main"] || !gotPlanIDs["plan-b"] {
		t.Fatalf("remaining plan ids = %v, want plan-main and plan-b", gotPlanIDs)
	}

	remainingChat, err := store.ListChatMessages(ctx, "cascade-game")
	if err != nil {
		t.Fatalf("ListChatMessages: %v", err)
	}
	if len(remainingChat) != 2 {
		t.Fatalf("remaining chat = %d, want 2", len(remainingChat))
	}
	for _, msg := range remainingChat {
		if msg.BranchID == "fork-a" {
			t.Fatal("fork-a chat survived cascade delete")
		}
	}
	if remainingChat[0].Content != "main chat" || remainingChat[1].Content != "fork b chat" {
		t.Fatalf("remaining chat contents = %q, %q", remainingChat[0].Content, remainingChat[1].Content)
	}
}
