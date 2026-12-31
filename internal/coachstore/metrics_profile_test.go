package coachstore

import (
	"testing"
)

func TestMetricsQueriesAndProfileCounts(t *testing.T) {
	store := openMemoryStore(t)
	ctx := testContext()

	mustCreateGame(t, store, &Game{
		ID:         "completed-old",
		CreatedAt:  "2026-06-01T10:00:00Z",
		UpdatedAt:  "2026-06-01T10:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusCompleted,
		Result:     ptr("1-0"),
	}, "")
	mustCreateGame(t, store, &Game{
		ID:         "completed-new",
		CreatedAt:  "2026-06-03T10:00:00Z",
		UpdatedAt:  "2026-06-03T10:00:00Z",
		HumanColor: "black",
		LevelKey:   "casual",
		Status:     GameStatusCompleted,
		Result:     ptr("0-1"),
	}, "")
	mustCreateGame(t, store, &Game{
		ID:         "still-active",
		CreatedAt:  "2026-06-04T10:00:00Z",
		UpdatedAt:  "2026-06-04T10:00:00Z",
		HumanColor: "white",
		LevelKey:   "casual",
		Status:     GameStatusActive,
	}, "")

	metrics := []CoachingMetric{
		{GameID: "completed-old", CreatedAt: "2026-06-01T11:00:00Z", Kind: MetricKindMoveGrade, Ply: ptr[int64](1), LossCP: ptr[int64](12), GradeCode: ptr("good"), DetailJSON: `{"n":1}`},
		{GameID: "completed-old", CreatedAt: "2026-06-01T12:00:00Z", Kind: MetricKindPlanCheck, Ply: ptr[int64](2), DetailJSON: `{"n":2}`},
		{GameID: "completed-new", CreatedAt: "2026-06-03T11:00:00Z", Kind: MetricKindMoveGrade, Ply: ptr[int64](3), LossCP: ptr[int64](40), GradeCode: ptr("mistake"), Motif: ptr("hanging_piece"), DetailJSON: `{"n":3}`},
		{GameID: "completed-new", CreatedAt: "2026-06-03T12:00:00Z", Kind: MetricKindPlanCheck, Ply: ptr[int64](4), DetailJSON: `{"n":4}`},
		{GameID: "completed-new", CreatedAt: "2026-06-03T13:00:00Z", Kind: MetricKindGameSummary, DetailJSON: `{"n":5}`},
		{GameID: "still-active", CreatedAt: "2026-06-04T11:00:00Z", Kind: MetricKindMoveGrade, Ply: ptr[int64](5), LossCP: ptr[int64](8), GradeCode: ptr("best"), DetailJSON: `{"n":6}`},
		{GameID: "still-active", CreatedAt: "2026-06-04T12:00:00Z", Kind: MetricKindPlanCheck, Ply: ptr[int64](6), DetailJSON: `{"n":7}`},
	}
	for i := range metrics {
		if err := store.RecordCoachingMetric(ctx, &metrics[i]); err != nil {
			t.Fatalf("RecordCoachingMetric(%d): %v", i, err)
		}
	}

	listed, err := store.ListCoachingMetrics(ctx, "completed-new", nil)
	if err != nil {
		t.Fatalf("ListCoachingMetrics: %v", err)
	}
	if len(listed) != 3 {
		t.Fatalf("completed-new metrics = %d, want 3", len(listed))
	}
	assertMetricOrder(t, listed, []string{"2026-06-03T11:00:00Z", "2026-06-03T12:00:00Z", "2026-06-03T13:00:00Z"})
	if listed[0].Kind != MetricKindMoveGrade || listed[1].Kind != MetricKindPlanCheck || listed[2].Kind != MetricKindGameSummary {
		t.Fatalf("completed-new kinds = %s, %s, %s", listed[0].Kind, listed[1].Kind, listed[2].Kind)
	}

	kind := MetricKindPlanCheck
	filtered, err := store.ListCoachingMetrics(ctx, "completed-new", &kind)
	if err != nil {
		t.Fatalf("ListCoachingMetrics kind filter: %v", err)
	}
	if len(filtered) != 1 || filtered[0].Kind != MetricKindPlanCheck {
		t.Fatalf("kind filter = %+v, want one plan_check", filtered)
	}

	recent, err := store.RecentCoachingMetrics(ctx, 3)
	if err != nil {
		t.Fatalf("RecentCoachingMetrics: %v", err)
	}
	if len(recent) != 3 {
		t.Fatalf("RecentCoachingMetrics len = %d, want 3", len(recent))
	}
	assertMetricOrder(t, recent, []string{"2026-06-03T13:00:00Z", "2026-06-04T11:00:00Z", "2026-06-04T12:00:00Z"})

	recentOne, err := store.CoachingMetricsForRecentGames(ctx, 1)
	if err != nil {
		t.Fatalf("CoachingMetricsForRecentGames(1): %v", err)
	}
	if len(recentOne) != 3 {
		t.Fatalf("recent completed gameLimit=1 metrics = %d, want 3", len(recentOne))
	}
	for _, metric := range recentOne {
		if metric.GameID != "completed-new" {
			t.Fatalf("gameLimit=1 included game %q, want only completed-new", metric.GameID)
		}
	}
	assertMetricOrder(t, recentOne, []string{"2026-06-03T11:00:00Z", "2026-06-03T12:00:00Z", "2026-06-03T13:00:00Z"})

	recentTwo, err := store.CoachingMetricsForRecentGames(ctx, 2)
	if err != nil {
		t.Fatalf("CoachingMetricsForRecentGames(2): %v", err)
	}
	if len(recentTwo) != 5 {
		t.Fatalf("recent completed gameLimit=2 metrics = %d, want 5", len(recentTwo))
	}
	for _, metric := range recentTwo {
		if metric.GameID == "still-active" {
			t.Fatal("CoachingMetricsForRecentGames included active-game metrics")
		}
	}
	assertMetricOrder(t, recentTwo, []string{
		"2026-06-01T11:00:00Z",
		"2026-06-01T12:00:00Z",
		"2026-06-03T11:00:00Z",
		"2026-06-03T12:00:00Z",
		"2026-06-03T13:00:00Z",
	})

	_, counts, err := store.LearnerProfileWithCounts(ctx)
	if err != nil {
		t.Fatalf("LearnerProfileWithCounts: %v", err)
	}
	if counts.CompletedGames != 2 {
		t.Fatalf("completed_games = %d, want 2", counts.CompletedGames)
	}
	if counts.ActiveGames != 1 {
		t.Fatalf("active_games = %d, want 1", counts.ActiveGames)
	}
	if counts.MoveGradeMetrics != 3 {
		t.Fatalf("move_grade = %d, want 3", counts.MoveGradeMetrics)
	}
	if counts.PlanCheckMetrics != 3 {
		t.Fatalf("plan_check = %d, want 3", counts.PlanCheckMetrics)
	}
	if counts.GameSummaryMetrics != 1 {
		t.Fatalf("game_summary = %d, want 1", counts.GameSummaryMetrics)
	}
}

func assertMetricOrder(t *testing.T, metrics []CoachingMetric, createdAt []string) {
	t.Helper()
	if len(metrics) != len(createdAt) {
		t.Fatalf("metric count = %d, want %d", len(metrics), len(createdAt))
	}
	for i := range createdAt {
		if metrics[i].CreatedAt != createdAt[i] {
			t.Fatalf("metric[%d].created_at = %q, want %q", i, metrics[i].CreatedAt, createdAt[i])
		}
		if i > 0 && metrics[i].ID <= metrics[i-1].ID && metrics[i].CreatedAt == metrics[i-1].CreatedAt {
			t.Fatalf("metric ids not ascending at %d: %d then %d", i, metrics[i-1].ID, metrics[i].ID)
		}
	}
}
