package coachstore

import (
	"slices"
	"testing"
)

func TestDeleteAfterPlyTrimsTargetGameOnly(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{ID: "trim-target", HumanColor: "white", LevelKey: "beginner"}, "")
	mustCreateGame(t, store, &Game{ID: "trim-other", HumanColor: "black", LevelKey: "beginner"}, "")

	seedChatAndMetrics(t, store, "trim-target", []int64{1, 2, 3, 4})
	seedChatAndMetrics(t, store, "trim-other", []int64{1, 2, 3, 4})

	// Append a game_summary (NULL ply) on the target game; it must survive trim.
	if err := store.RecordCoachingMetric(ctx, &CoachingMetric{
		GameID:    "trim-target",
		CreatedAt: "2026-01-01T12:00:00Z",
		Kind:      MetricKindGameSummary,
		DetailJSON: `{"acpl":42}`,
	}); err != nil {
		t.Fatalf("record game_summary: %v", err)
	}

	const afterPly int64 = 2

	if err := store.DeleteChatMessagesAfterPly(ctx, "trim-target", afterPly); err != nil {
		t.Fatalf("DeleteChatMessagesAfterPly: %v", err)
	}
	if err := store.DeleteCoachingMetricsAfterPly(ctx, "trim-target", afterPly); err != nil {
		t.Fatalf("DeleteCoachingMetricsAfterPly: %v", err)
	}

	targetChat, err := store.ListChatMessages(ctx, "trim-target")
	if err != nil {
		t.Fatalf("ListChatMessages target: %v", err)
	}
	assertPlyIndexes(t, "chat trim-target", targetChat, []int64{1, 2})

	otherChat, err := store.ListChatMessages(ctx, "trim-other")
	if err != nil {
		t.Fatalf("ListChatMessages other: %v", err)
	}
	assertPlyIndexes(t, "chat trim-other", otherChat, []int64{1, 2, 3, 4})

	kind := MetricKindMoveGrade
	targetMetrics, err := store.ListCoachingMetrics(ctx, "trim-target", &kind)
	if err != nil {
		t.Fatalf("ListCoachingMetrics target: %v", err)
	}
	assertMetricPlies(t, "metrics trim-target", targetMetrics, []int64{1, 2})

	otherMetrics, err := store.ListCoachingMetrics(ctx, "trim-other", &kind)
	if err != nil {
		t.Fatalf("ListCoachingMetrics other: %v", err)
	}
	assertMetricPlies(t, "metrics trim-other", otherMetrics, []int64{1, 2, 3, 4})

	allTargetMetrics, err := store.ListCoachingMetrics(ctx, "trim-target", nil)
	if err != nil {
		t.Fatalf("ListCoachingMetrics target all kinds: %v", err)
	}
	var nullPlySummary int
	for _, m := range allTargetMetrics {
		if m.Kind == MetricKindGameSummary && m.Ply == nil {
			nullPlySummary++
		}
	}
	if nullPlySummary != 1 {
		t.Fatalf("expected one NULL-ply game_summary on trim-target after trim, got %d", nullPlySummary)
	}
}

func TestDeleteAfterPlyKeepsBoundaryHalfMove(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{ID: "boundary", HumanColor: "white", LevelKey: "beginner"}, "")
	seedChatAndMetrics(t, store, "boundary", []int64{1, 2, 3})

	const afterPly int64 = 2

	if err := store.DeleteChatMessagesAfterPly(ctx, "boundary", afterPly); err != nil {
		t.Fatalf("DeleteChatMessagesAfterPly: %v", err)
	}
	if err := store.DeleteCoachingMetricsAfterPly(ctx, "boundary", afterPly); err != nil {
		t.Fatalf("DeleteCoachingMetricsAfterPly: %v", err)
	}

	chat, err := store.ListChatMessages(ctx, "boundary")
	if err != nil {
		t.Fatalf("ListChatMessages: %v", err)
	}
	assertPlyIndexes(t, "chat", chat, []int64{1, 2})

	kind := MetricKindMoveGrade
	metrics, err := store.ListCoachingMetrics(ctx, "boundary", &kind)
	if err != nil {
		t.Fatalf("ListCoachingMetrics: %v", err)
	}
	assertMetricPlies(t, "move_grade", metrics, []int64{1, 2})
}

func seedChatAndMetrics(t *testing.T, store *Store, gameID string, plies []int64) {
	t.Helper()
	ctx := testContext()
	for _, ply := range plies {
		msg := &ChatMessage{
			GameID:    gameID,
			PlyIndex:  ply,
			FEN:       StandardStartFEN,
			Role:      "coach",
			Content:   "note",
			CreatedAt: "2026-01-01T10:00:00Z",
		}
		if err := store.AppendChatMessage(ctx, msg); err != nil {
			t.Fatalf("AppendChatMessage game=%s ply=%d: %v", gameID, ply, err)
		}
		metric := &CoachingMetric{
			GameID:     gameID,
			CreatedAt:  "2026-01-01T10:00:00Z",
			Kind:       MetricKindMoveGrade,
			Ply:        ptr(ply),
			LossCP:     ptr[int64](10),
			GradeCode:  ptr("good"),
			DetailJSON: `{"played_uci":"e2e4"}`,
		}
		if err := store.RecordCoachingMetric(ctx, metric); err != nil {
			t.Fatalf("RecordCoachingMetric game=%s ply=%d: %v", gameID, ply, err)
		}
	}
}

func assertPlyIndexes(t *testing.T, label string, msgs []ChatMessage, want []int64) {
	t.Helper()
	got := make([]int64, len(msgs))
	for i, m := range msgs {
		got[i] = m.PlyIndex
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s ply_index: got %v want %v", label, got, want)
	}
}

func TestDeletePlanBranchesAfterPlyTrimsFuturePliesOnBranch(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()
	mustCreateGame(t, store, &Game{ID: "plan-trim", HumanColor: "white", LevelKey: "beginner"}, "")
	branch := MainBranchID
	for _, ply := range []int64{1, 2, 3, 4} {
		if err := store.SavePlanBranch(ctx, &PlanBranch{
			ID:       "plan-" + string(rune('a'+int(ply))),
			GameID:   "plan-trim",
			BranchID: branch,
			PlyIndex: ply,
			StartFEN: StandardStartFEN,
		}); err != nil {
			t.Fatalf("save plan ply %d: %v", ply, err)
		}
	}
	if err := store.DeletePlanBranchesAfterPly(ctx, "plan-trim", branch, 2); err != nil {
		t.Fatalf("DeletePlanBranchesAfterPly: %v", err)
	}
	plans, err := store.ListPlanBranches(ctx, "plan-trim", nil)
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	var mainPlies []int64
	for _, p := range plans {
		if p.BranchID == branch {
			mainPlies = append(mainPlies, p.PlyIndex)
		}
	}
	if !slices.Equal(mainPlies, []int64{1, 2}) {
		t.Fatalf("main branch plan plies got %v want [1 2]", mainPlies)
	}
}

func assertMetricPlies(t *testing.T, label string, metrics []CoachingMetric, want []int64) {
	t.Helper()
	got := make([]int64, len(metrics))
	for i, m := range metrics {
		if m.Ply == nil {
			t.Fatalf("%s[%d]: nil ply", label, i)
		}
		got[i] = *m.Ply
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s plies: got %v want %v", label, got, want)
	}
}