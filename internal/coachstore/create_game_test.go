package coachstore

import (
	"testing"
)

func TestCreateGameInsertsMainBranch(t *testing.T) {
	store := openMemoryStore(t)

	mustCreateGame(t, store, &Game{
		ID:         "game-standard",
		HumanColor: "white",
		LevelKey:   "casual",
	}, "")

	loaded := mustLoadGame(t, store, "game-standard")
	if loaded.Game.Status != GameStatusActive {
		t.Fatalf("status = %q, want %q", loaded.Game.Status, GameStatusActive)
	}
	if loaded.Game.ActiveBranchID != MainBranchID {
		t.Fatalf("active_branch_id = %q, want %q", loaded.Game.ActiveBranchID, MainBranchID)
	}
	if len(loaded.Branches) != 1 {
		t.Fatalf("branch count = %d, want 1", len(loaded.Branches))
	}

	main := loaded.Branches[0]
	if main.ID != MainBranchID {
		t.Fatalf("branch id = %q, want %q", main.ID, MainBranchID)
	}
	if main.GameID != "game-standard" {
		t.Fatalf("branch game_id = %q, want game-standard", main.GameID)
	}
	if main.ForkPly != 0 {
		t.Fatalf("fork_ply = %d, want 0", main.ForkPly)
	}
	if main.ParentBranchID != nil {
		t.Fatalf("parent_branch_id = %v, want nil", main.ParentBranchID)
	}
	if main.Label != MainBranchLabel {
		t.Fatalf("label = %q, want %q", main.Label, MainBranchLabel)
	}
	if main.StartFEN != StandardStartFEN {
		t.Fatalf("start_fen = %q, want %q", main.StartFEN, StandardStartFEN)
	}
	if main.RootMovesUCIJSON != "[]" {
		t.Fatalf("root_moves_uci_json = %q, want []", main.RootMovesUCIJSON)
	}
	if main.HistoryJSON != "[]" {
		t.Fatalf("history_json = %q, want []", main.HistoryJSON)
	}

	customFEN := "8/8/8/8/8/8/8/4K2k w - - 0 1"
	mustCreateGame(t, store, &Game{
		ID:         "game-custom",
		HumanColor: "black",
		LevelKey:   "club",
	}, customFEN)

	custom := mustLoadGame(t, store, "game-custom")
	if len(custom.Branches) != 1 {
		t.Fatalf("custom game branch count = %d, want 1", len(custom.Branches))
	}
	customMain := custom.Branches[0]
	if customMain.StartFEN != customFEN {
		t.Fatalf("custom start_fen = %q, want %q", customMain.StartFEN, customFEN)
	}
	if customMain.RootMovesUCIJSON != "[]" || customMain.HistoryJSON != "[]" {
		t.Fatalf("custom main json = %q / %q, want [] / []", customMain.RootMovesUCIJSON, customMain.HistoryJSON)
	}
	if customMain.Label != MainBranchLabel || customMain.ID != MainBranchID {
		t.Fatalf("custom main branch = %+v", customMain)
	}
}

func TestUpsertGameBranchUsesCompositeKey(t *testing.T) {
	store := openMemoryStore(t)

	mustCreateGame(t, store, &Game{ID: "game-a", HumanColor: "white", LevelKey: "casual"}, "")
	mustCreateGame(t, store, &Game{ID: "game-b", HumanColor: "black", LevelKey: "casual"}, "")

	forkA := GameBranch{
		GameID:           "game-a",
		ID:               "fork-1",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          2,
		Label:            "Game A fork",
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["e2e4"]`,
		HistoryJSON:      `["e2e4"]`,
	}
	forkB := GameBranch{
		GameID:           "game-b",
		ID:               "fork-1",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          4,
		Label:            "Game B fork",
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["d2d4"]`,
		HistoryJSON:      `["d2d4"]`,
	}
	if err := store.UpsertGameBranch(testContext(), &forkA); err != nil {
		t.Fatalf("upsert game-a fork-1: %v", err)
	}
	if err := store.UpsertGameBranch(testContext(), &forkB); err != nil {
		t.Fatalf("upsert game-b fork-1: %v", err)
	}

	forkA.Label = "Game A fork updated"
	forkA.HistoryJSON = `["e2e4","e7e5"]`
	if err := store.UpsertGameBranch(testContext(), &forkA); err != nil {
		t.Fatalf("update game-a fork-1: %v", err)
	}

	branchesA, err := store.ListGameBranches(testContext(), "game-a")
	if err != nil {
		t.Fatalf("ListGameBranches(game-a): %v", err)
	}
	branchesB, err := store.ListGameBranches(testContext(), "game-b")
	if err != nil {
		t.Fatalf("ListGameBranches(game-b): %v", err)
	}

	gotA := findBranch(t, branchesA, "fork-1")
	if gotA.Label != "Game A fork updated" {
		t.Fatalf("game-a fork-1 label = %q, want updated label", gotA.Label)
	}
	if gotA.HistoryJSON != `["e2e4","e7e5"]` {
		t.Fatalf("game-a fork-1 history = %q", gotA.HistoryJSON)
	}

	gotB := findBranch(t, branchesB, "fork-1")
	assertBranchEqual(t, gotB, forkB)
}
