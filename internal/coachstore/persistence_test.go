package coachstore

import (
	"testing"

	"go.laravel.com/db"
)

func TestCloseReopenPreservesFullState(t *testing.T) {
	path := isolatedTempDBPath(t)
	store := openStore(t, Options{Path: path})
	ctx := testContext()

	active := &Game{
		ID:             "game-active",
		CreatedAt:      "2026-02-01T10:00:00Z",
		UpdatedAt:      "2026-02-01T12:00:00Z",
		HumanColor:     "white",
		LevelKey:       "casual",
		TargetElo:      ptr[int64](1100),
		Status:         GameStatusActive,
		ActiveBranchID: "fork-1",
		PGNSnapshot:    "1. e4 e5",
	}
	mustCreateGame(t, store, active, "")

	main := GameBranch{
		GameID:           active.ID,
		ID:               MainBranchID,
		ForkPly:          0,
		Label:            MainBranchLabel,
		StartFEN:         StandardStartFEN,
		RootMovesUCIJSON: `["e2e4","e7e5"]`,
		HistoryJSON:      `["e2e4","e7e5"]`,
	}
	if err := store.UpsertGameBranch(ctx, &main); err != nil {
		t.Fatalf("upsert main: %v", err)
	}

	fork := GameBranch{
		GameID:           active.ID,
		ID:               "fork-1",
		ParentBranchID:   ptr(MainBranchID),
		ForkPly:          1,
		Label:            "After 1.e4",
		StartFEN:         "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
		RootMovesUCIJSON: `["e2e4"]`,
		HistoryJSON:      `["c7c5"]`,
	}
	if err := store.UpsertGameBranch(ctx, &fork); err != nil {
		t.Fatalf("upsert fork: %v", err)
	}

	mainPlan := PlanBranch{
		ID:           "plan-main",
		GameID:       active.ID,
		BranchID:     MainBranchID,
		PlyIndex:     2,
		StartFEN:     StandardStartFEN,
		MovesUCIJSON: `["g1f3"]`,
		MovesSANJSON: `["Nf3"]`,
		Note:         "develop the knight",
		Holds:        1,
		ResultJSON:   `{"holds":true}`,
		CreatedAt:    "2026-02-01T10:05:00Z",
	}
	forkPlan := PlanBranch{
		ID:           "plan-fork",
		GameID:       active.ID,
		BranchID:     "fork-1",
		PlyIndex:     1,
		StartFEN:     fork.StartFEN,
		MovesUCIJSON: `["c7c5"]`,
		MovesSANJSON: `["c5"]`,
		Note:         "try sicilian",
		Holds:        0,
		BreakPly:     ptr[int64](1),
		ResultJSON:   `{"holds":false}`,
		CreatedAt:    "2026-02-01T10:06:00Z",
	}
	if err := store.SavePlanBranch(ctx, &mainPlan); err != nil {
		t.Fatalf("save main plan: %v", err)
	}
	if err := store.SavePlanBranch(ctx, &forkPlan); err != nil {
		t.Fatalf("save fork plan: %v", err)
	}

	chatUser := ChatMessage{
		GameID:         active.ID,
		BranchID:       MainBranchID,
		PlyIndex:       2,
		FEN:            StandardStartFEN,
		Role:           "user",
		Content:        "What should I look at?",
		UIActionsJSON:  "[]",
		Fallback:       0,
		FallbackReason: "",
		CreatedAt:      "2026-02-01T10:07:00Z",
	}
	chatCoach := ChatMessage{
		GameID:         active.ID,
		BranchID:       "fork-1",
		PlyIndex:       1,
		FEN:            fork.StartFEN,
		Role:           "coach",
		Content:        "Check the center.",
		UIActionsJSON:  `[{"type":"highlight_squares","squares":["e4"]}]`,
		Fallback:       1,
		FallbackReason: "offline",
		CreatedAt:      "2026-02-01T10:08:00Z",
	}
	if err := store.AppendChatMessage(ctx, &chatUser); err != nil {
		t.Fatalf("append user chat: %v", err)
	}
	if err := store.AppendChatMessage(ctx, &chatCoach); err != nil {
		t.Fatalf("append coach chat: %v", err)
	}

	moveGrade := CoachingMetric{
		GameID:     active.ID,
		CreatedAt:  "2026-02-01T10:09:00Z",
		Kind:       MetricKindMoveGrade,
		Ply:        ptr[int64](2),
		LossCP:     ptr[int64](35),
		GradeCode:  ptr("inaccuracy"),
		Motif:      ptr("hanging_piece"),
		DetailJSON: `{"played_uci":"e7e5"}`,
	}
	planCheck := CoachingMetric{
		GameID:     active.ID,
		CreatedAt:  "2026-02-01T10:10:00Z",
		Kind:       MetricKindPlanCheck,
		Ply:        ptr[int64](2),
		DetailJSON: `{"holds":true}`,
	}
	if err := store.RecordCoachingMetric(ctx, &moveGrade); err != nil {
		t.Fatalf("record move_grade: %v", err)
	}
	if err := store.RecordCoachingMetric(ctx, &planCheck); err != nil {
		t.Fatalf("record plan_check: %v", err)
	}

	lessonDone := LessonProgress{
		ID:          "board-and-pieces",
		Status:      "completed",
		Attempts:    2,
		CompletedAt: ptr("2026-02-01T09:00:00Z"),
		DetailJSON:  `{"exercise_index":3}`,
	}
	lessonOpen := LessonProgress{
		ID:         "king-safety",
		Status:     "in_progress",
		Attempts:   1,
		DetailJSON: `{"exercise_index":1}`,
	}
	if err := store.SaveLessonProgress(ctx, &lessonDone); err != nil {
		t.Fatalf("save completed lesson: %v", err)
	}
	if err := store.SaveLessonProgress(ctx, &lessonOpen); err != nil {
		t.Fatalf("save in-progress lesson: %v", err)
	}

	targetJSON := `{"level_key":"casual","target_elo":1100}`
	focusJSON := `{"motifs":["hanging_piece"]}`
	if err := store.UpdateLearnerProfile(ctx, db.Values{
		"estimated_elo":        int64(1120),
		"rating_rd":            210.5,
		"adaptive_enabled":     int64(0),
		"target_level_json":    targetJSON,
		"onboarding_completed": int64(1),
		"focus_summary_json":   focusJSON,
	}); err != nil {
		t.Fatalf("UpdateLearnerProfile: %v", err)
	}

	beforeGame := mustLoadGame(t, store, active.ID)
	if beforeGame.Game.Status != GameStatusActive {
		t.Fatalf("persisted game status = %q, want %q", beforeGame.Game.Status, GameStatusActive)
	}
	beforeLatest, err := store.LatestActiveGame(ctx)
	if err != nil {
		t.Fatalf("LatestActiveGame before close: %v", err)
	}
	if beforeLatest.Game.ID != active.ID {
		t.Fatalf("LatestActiveGame before close = %q, want %q", beforeLatest.Game.ID, active.ID)
	}

	beforeMetrics, err := store.ListCoachingMetrics(ctx, active.ID, nil)
	if err != nil {
		t.Fatalf("ListCoachingMetrics before close: %v", err)
	}
	beforeLessons, err := store.ListLessonProgress(ctx)
	if err != nil {
		t.Fatalf("ListLessonProgress before close: %v", err)
	}
	beforeLesson, err := store.GetLessonProgress(ctx, lessonDone.ID)
	if err != nil {
		t.Fatalf("GetLessonProgress before close: %v", err)
	}
	beforeProfile := mustGetProfile(t, store)
	assertProfileFields(t, beforeProfile, 1120, 210.5, 0, 1, ptr(targetJSON), ptr(focusJSON))

	if err := store.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := reopenStore(t, path)

	afterGame := mustLoadGame(t, reopened, active.ID)
	assertLoadedGameEqual(t, afterGame, beforeGame)
	if afterGame.Game.Status != GameStatusActive {
		t.Fatalf("reopened game status = %q, want %q", afterGame.Game.Status, GameStatusActive)
	}

	afterLatest, err := reopened.LatestActiveGame(ctx)
	if err != nil {
		t.Fatalf("LatestActiveGame after reopen: %v", err)
	}
	assertLoadedGameEqual(t, afterLatest, beforeLatest)
	if afterLatest.Game.Status != GameStatusActive {
		t.Fatalf("LatestActiveGame status = %q, want %q", afterLatest.Game.Status, GameStatusActive)
	}

	afterMetrics, err := reopened.ListCoachingMetrics(ctx, active.ID, nil)
	if err != nil {
		t.Fatalf("ListCoachingMetrics after reopen: %v", err)
	}
	if len(afterMetrics) != len(beforeMetrics) {
		t.Fatalf("metrics len = %d, want %d", len(afterMetrics), len(beforeMetrics))
	}
	for i := range beforeMetrics {
		assertMetricEqual(t, afterMetrics[i], beforeMetrics[i])
	}

	afterLesson, err := reopened.GetLessonProgress(ctx, lessonDone.ID)
	if err != nil {
		t.Fatalf("GetLessonProgress after reopen: %v", err)
	}
	assertLessonEqual(t, *afterLesson, *beforeLesson)

	afterLessons, err := reopened.ListLessonProgress(ctx)
	if err != nil {
		t.Fatalf("ListLessonProgress after reopen: %v", err)
	}
	if len(afterLessons) != len(beforeLessons) {
		t.Fatalf("lessons len = %d, want %d", len(afterLessons), len(beforeLessons))
	}
	for i := range beforeLessons {
		assertLessonEqual(t, afterLessons[i], beforeLessons[i])
	}

	afterProfile := mustGetProfile(t, reopened)
	assertProfileFields(t, afterProfile, 1120, 210.5, 0, 1, ptr(targetJSON), ptr(focusJSON))
	if afterProfile.UpdatedAt != beforeProfile.UpdatedAt {
		t.Fatalf("profile updated_at = %q, want %q", afterProfile.UpdatedAt, beforeProfile.UpdatedAt)
	}
}

func TestSaveGameAbandonedStatusRoundTrip(t *testing.T) {
	path := isolatedTempDBPath(t)
	store := openStore(t, Options{Path: path})
	ctx := testContext()

	mustCreateGame(t, store, &Game{
		ID:         "still-active",
		CreatedAt:  "2026-03-01T10:00:00Z",
		UpdatedAt:  "2026-03-01T10:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusActive,
	}, "")

	mustCreateGame(t, store, &Game{
		ID:         "left-behind",
		CreatedAt:  "2026-03-01T11:00:00Z",
		UpdatedAt:  "2026-03-01T11:00:00Z",
		HumanColor: "black",
		LevelKey:   "casual",
		Status:     GameStatusActive,
	}, "")

	abandoned := mustLoadGame(t, store, "left-behind").Game
	abandoned.Status = GameStatusAbandoned
	if err := store.SaveGame(ctx, &abandoned); err != nil {
		t.Fatalf("SaveGame abandoned: %v", err)
	}

	if err := store.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened := reopenStore(t, path)
	loaded := mustLoadGame(t, reopened, "left-behind")
	if loaded.Game.Status != GameStatusAbandoned {
		t.Fatalf("reopened status = %q, want %q", loaded.Game.Status, GameStatusAbandoned)
	}

	latest, err := reopened.LatestActiveGame(ctx)
	if err != nil {
		t.Fatalf("LatestActiveGame: %v", err)
	}
	if latest.Game.ID != "still-active" {
		t.Fatalf("LatestActiveGame = %q, want still-active (abandoned must be ignored)", latest.Game.ID)
	}

	_, counts, err := reopened.LearnerProfileWithCounts(ctx)
	if err != nil {
		t.Fatalf("LearnerProfileWithCounts: %v", err)
	}
	if counts.ActiveGames != 1 {
		t.Fatalf("active_games = %d, want 1", counts.ActiveGames)
	}
	if counts.CompletedGames != 0 {
		t.Fatalf("completed_games = %d, want 0", counts.CompletedGames)
	}
}
