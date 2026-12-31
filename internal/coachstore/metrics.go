package coachstore

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/model"
)

const defaultMetricDetailJSON = "{}"

// RecordCoachingMetric inserts metric. An empty CreatedAt is filled with the
// current RFC3339 UTC timestamp, and an empty DetailJSON becomes "{}".
func (s *Store) RecordCoachingMetric(ctx context.Context, metric *CoachingMetric) error {
	if metric == nil {
		return fmt.Errorf("coachstore: RecordCoachingMetric: metric is nil")
	}

	ctx = s.Context(ctx)
	if metric.CreatedAt == "" {
		metric.CreatedAt = NowTimestamp()
	}
	if metric.DetailJSON == "" {
		metric.DetailJSON = defaultMetricDetailJSON
	}

	return model.Create(ctx, metric)
}

// ListCoachingMetrics returns one game's metrics in chronological order:
// created_at ASC, then id ASC. When kind is non-nil, only that kind is
// returned.
func (s *Store) ListCoachingMetrics(ctx context.Context, gameID string, kind *string) ([]CoachingMetric, error) {
	ctx = s.Context(ctx)

	q := model.Query[CoachingMetric]().
		WhereEq("game_id", gameID).
		OrderBy("created_at").
		OrderBy("id")
	if kind != nil {
		q = q.WhereEq("kind", *kind)
	}

	return q.Get(ctx)
}

// RecentCoachingMetrics returns the newest limit metrics globally.
//
// Rows are selected by created_at DESC, then id DESC, then reversed so the
// result is chronological (created_at ASC, id ASC) with the newest last.
// A limit of zero or less returns an empty slice.
func (s *Store) RecentCoachingMetrics(ctx context.Context, limit int) ([]CoachingMetric, error) {
	ctx = s.Context(ctx)
	if limit <= 0 {
		return []CoachingMetric{}, nil
	}

	metrics, err := model.Query[CoachingMetric]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	slices.Reverse(metrics)
	return metrics, nil
}

// CoachingMetricsForRecentGames returns metrics for the last gameLimit
// completed games. Completed games are chosen by games.updated_at DESC, then
// id DESC. Active and reserved abandoned games are excluded. Metrics in the
// result are chronological (created_at ASC, id ASC). A gameLimit of zero or
// less returns an empty slice.
func (s *Store) CoachingMetricsForRecentGames(ctx context.Context, gameLimit int) ([]CoachingMetric, error) {
	ctx = s.Context(ctx)
	if gameLimit <= 0 {
		return []CoachingMetric{}, nil
	}

	gameIDs, err := model.Query[Game]().
		WhereEq("status", GameStatusCompleted).
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Limit(gameLimit).
		Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}
	if len(gameIDs) == 0 {
		return []CoachingMetric{}, nil
	}

	return model.Query[CoachingMetric]().
		WhereIn("game_id", gameIDs).
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
}
