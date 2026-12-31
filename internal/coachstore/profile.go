package coachstore

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// learnerProfileID is the singleton learner_profile primary key.
const learnerProfileID int64 = 1

// learnerProfileFields are the persisted columns callers may change through
// UpdateLearnerProfile. id stays 1; updated_at is always rewritten.
var learnerProfileFields = []string{
	"estimated_elo",
	"rating_rd",
	"adaptive_enabled",
	"target_level_json",
	"onboarding_completed",
	"focus_summary_json",
}

// GetLearnerProfile returns the singleton learner_profile row (id=1).
func (s *Store) GetLearnerProfile(ctx context.Context) (*LearnerProfile, error) {
	ctx = s.Context(ctx)

	profile, err := model.Find[LearnerProfile](ctx, learnerProfileID)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// UpdateLearnerProfile updates the singleton profile (id=1) and sets
// updated_at to the current RFC3339 UTC timestamp. Allowed keys are
// estimated_elo, rating_rd, adaptive_enabled, target_level_json,
// onboarding_completed, and focus_summary_json. Other keys are ignored.
func (s *Store) UpdateLearnerProfile(ctx context.Context, values db.Values) error {
	ctx = s.Context(ctx)

	profile, err := model.Find[LearnerProfile](ctx, learnerProfileID)
	if err != nil {
		return err
	}

	updates := db.Values{
		"updated_at": NowTimestamp(),
	}
	for _, field := range learnerProfileFields {
		if value, ok := values[field]; ok {
			updates[field] = value
		}
	}

	return model.Update(ctx, &profile, updates)
}

// LearnerProfileWithCounts returns the singleton profile plus summary
// counts. Abandoned games are excluded from completed_games and
// active_games.
func (s *Store) LearnerProfileWithCounts(ctx context.Context) (*LearnerProfile, ProfileCounts, error) {
	ctx = s.Context(ctx)

	profile, err := s.GetLearnerProfile(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}

	completed, err := model.Query[Game]().WhereEq("status", GameStatusCompleted).Count(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}
	active, err := model.Query[Game]().WhereEq("status", GameStatusActive).Count(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}
	moveGrade, err := model.Query[CoachingMetric]().WhereEq("kind", MetricKindMoveGrade).Count(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}
	planCheck, err := model.Query[CoachingMetric]().WhereEq("kind", MetricKindPlanCheck).Count(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}
	gameSummary, err := model.Query[CoachingMetric]().WhereEq("kind", MetricKindGameSummary).Count(ctx)
	if err != nil {
		return nil, ProfileCounts{}, err
	}

	return profile, ProfileCounts{
		CompletedGames:     int64(completed),
		ActiveGames:        int64(active),
		MoveGradeMetrics:   int64(moveGrade),
		PlanCheckMetrics:   int64(planCheck),
		GameSummaryMetrics: int64(gameSummary),
	}, nil
}
