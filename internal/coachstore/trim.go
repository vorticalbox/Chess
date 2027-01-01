package coachstore

import (
	"context"

	"go.laravel.com/db"
)

// DeleteChatMessagesAfterPly removes chat_messages rows for gameID on branchID
// whose ply_index is strictly greater than ply. Rows at ply are kept (locked
// half-move count after undo). Other branches are untouched.
func (s *Store) DeleteChatMessagesAfterPly(ctx context.Context, gameID, branchID string, ply int64) error {
	ctx = s.Context(ctx)
	_, err := db.Table("chat_messages").
		WhereEq("game_id", gameID).
		WhereEq("branch_id", branchID).
		WhereGt("ply_index", ply).
		Delete(ctx)
	return err
}

// DeleteCoachingMetricsAfterPly removes coaching_metrics rows for gameID on
// branchID whose ply is set and strictly greater than ply. Rows at ply are kept.
// Metrics with NULL ply (for example game_summary) are never deleted here so
// undo trim does not drop end-of-game summaries keyed only by game_id.
func (s *Store) DeleteCoachingMetricsAfterPly(ctx context.Context, gameID, branchID string, ply int64) error {
	ctx = s.Context(ctx)
	_, err := db.Table("coaching_metrics").
		WhereEq("game_id", gameID).
		WhereEq("branch_id", branchID).
		WhereNotNull("ply").
		WhereGt("ply", ply).
		Delete(ctx)
	return err
}

// DeletePlanBranchesAfterPly removes plan_branches rows for gameID on branchID
// whose ply_index is strictly greater than ply.
func (s *Store) DeletePlanBranchesAfterPly(ctx context.Context, gameID, branchID string, ply int64) error {
	ctx = s.Context(ctx)
	_, err := db.Table("plan_branches").
		WhereEq("game_id", gameID).
		WhereEq("branch_id", branchID).
		WhereGt("ply_index", ply).
		Delete(ctx)
	return err
}