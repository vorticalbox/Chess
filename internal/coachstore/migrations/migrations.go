package migrations

import "go.laravel.com/db"

// All are the coach-store migrations. CoachStore applies them on the dedicated
// CHESS_COACH_DB SQLite file. They are not registered on DATABASE_URL and
// must not be added to database/migrations.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_coach_tables", Run: createCoachTables},
	{Name: "0002_01_01_000000_add_game_branch_outcome", Run: addGameBranchOutcome},
	{Name: "0003_01_01_000000_add_coaching_metrics_branch_id", Run: addCoachingMetricsBranchID},
}
