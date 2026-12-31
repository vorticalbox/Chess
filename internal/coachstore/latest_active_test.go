package coachstore

import (
	"testing"

	"go.laravel.com/db"
)

func TestLatestActiveGamePicksMostRecentlyUpdated(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{
		ID:         "older-active",
		CreatedAt:  "2026-05-01T10:00:00Z",
		UpdatedAt:  "2026-05-01T10:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusActive,
	}, "")
	mustCreateGame(t, store, &Game{
		ID:         "newer-active",
		CreatedAt:  "2026-05-01T11:00:00Z",
		UpdatedAt:  "2026-05-01T12:00:00Z",
		HumanColor: "black",
		LevelKey:   "club",
		Status:     GameStatusActive,
		PGNSnapshot: "1. d4",
	}, "")
	mustCreateGame(t, store, &Game{
		ID:         "newest-completed",
		CreatedAt:  "2026-05-01T13:00:00Z",
		UpdatedAt:  "2026-05-01T14:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusCompleted,
		Result:     ptr("1-0"),
		Termination: ptr("resign"),
	}, "")
	mustCreateGame(t, store, &Game{
		ID:         "newest-abandoned",
		CreatedAt:  "2026-05-01T15:00:00Z",
		UpdatedAt:  "2026-05-01T16:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusAbandoned,
	}, "")

	fork := GameBranch{
		GameID:           "newer-active",
		ID:               "fork-1",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          1,
		Label:            "Queen pawn try",
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["d2d4"]`,
		HistoryJSON:      `["d2d4","g8f6"]`,
	}
	if err := store.UpsertGameBranch(ctx, &fork); err != nil {
		t.Fatalf("upsert fork: %v", err)
	}

	plan := PlanBranch{
		ID:           "plan-newer",
		GameID:       "newer-active",
		BranchID:     "fork-1",
		PlyIndex:     1,
		StartFEN:     StandardStartFEN,
		MovesUCIJSON: `["g8f6"]`,
		MovesSANJSON: `["Nf6"]`,
		Note:         "develop",
		Holds:        1,
		ResultJSON:   `{"holds":true}`,
		CreatedAt:    "2026-05-01T12:01:00Z",
	}
	if err := store.SavePlanBranch(ctx, &plan); err != nil {
		t.Fatalf("SavePlanBranch: %v", err)
	}

	chat := ChatMessage{
		GameID:        "newer-active",
		BranchID:      MainBranchID,
		FEN:           StandardStartFEN,
		Role:          "user",
		Content:       "Resume this game",
		UIActionsJSON: "[]",
		CreatedAt:     "2026-05-01T12:02:00Z",
	}
	if err := store.AppendChatMessage(ctx, &chat); err != nil {
		t.Fatalf("AppendChatMessage: %v", err)
	}

	// Give the older active game its own rows so a narrow LatestActiveGame
	// implementation cannot accidentally return the newer game's aggregate.
	olderChat := ChatMessage{
		GameID:    "older-active",
		BranchID:  MainBranchID,
		FEN:       StandardStartFEN,
		Role:      "user",
		Content:   "older game chat",
		CreatedAt: "2026-05-01T10:01:00Z",
	}
	if err := store.AppendChatMessage(ctx, &olderChat); err != nil {
		t.Fatalf("AppendChatMessage older: %v", err)
	}

	latest, err := store.LatestActiveGame(ctx)
	if err != nil {
		t.Fatalf("LatestActiveGame: %v", err)
	}
	if latest.Game.ID != "newer-active" {
		t.Fatalf("LatestActiveGame id = %q, want newer-active", latest.Game.ID)
	}

	loaded, err := store.LoadGame(ctx, "newer-active")
	if err != nil {
		t.Fatalf("LoadGame(newer-active): %v", err)
	}
	assertLoadedGameEqual(t, latest, loaded)

	if len(latest.Branches) != 2 {
		t.Fatalf("LatestActiveGame branches = %d, want 2", len(latest.Branches))
	}
	findBranch(t, latest.Branches, MainBranchID)
	findBranch(t, latest.Branches, "fork-1")
	if len(latest.Plans) != 1 || latest.Plans[0].ID != "plan-newer" {
		t.Fatalf("LatestActiveGame plans = %+v, want plan-newer", latest.Plans)
	}
	if len(latest.Chat) != 1 || latest.Chat[0].Content != "Resume this game" {
		t.Fatalf("LatestActiveGame chat = %+v, want the newer game's chat", latest.Chat)
	}

	if err := store.SaveGame(ctx, &Game{
		ID:         "older-active",
		CreatedAt:  "2026-05-01T10:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusCompleted,
		Result:     ptr("1/2-1/2"),
	}); err != nil {
		t.Fatalf("complete older-active: %v", err)
	}
	abandoned := mustLoadGame(t, store, "newer-active").Game
	abandoned.Status = GameStatusAbandoned
	if err := store.SaveGame(ctx, &abandoned); err != nil {
		t.Fatalf("abandon newer-active: %v", err)
	}

	_, err = store.LatestActiveGame(ctx)
	if !db.IsNotFound(err) {
		t.Fatalf("LatestActiveGame after no active games: err=%v, want not found", err)
	}
}
