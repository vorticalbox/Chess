package coachstore

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SavePlanBranch inserts or replaces a plan_branches row keyed by id.
// Empty CreatedAt is filled with an RFC3339 UTC timestamp on insert and
// preserved from the stored row on update. Empty Note stays ""; empty JSON
// columns become "[]" for move lists and "{}" for result_json.
func (s *Store) SavePlanBranch(ctx context.Context, plan *PlanBranch) error {
	if plan == nil {
		return fmt.Errorf("coachstore: save plan branch: plan is nil")
	}
	if plan.ID == "" {
		return fmt.Errorf("coachstore: save plan branch: id is required")
	}

	ctx = s.Context(ctx)
	normalizePlanBranch(plan)

	existing, err := model.Find[PlanBranch](ctx, plan.ID)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		if plan.CreatedAt == "" {
			plan.CreatedAt = NowTimestamp()
		}
		return model.Create(ctx, plan)
	}

	if plan.CreatedAt == "" {
		plan.CreatedAt = existing.CreatedAt
	}
	return model.Save(ctx, plan)
}

func normalizePlanBranch(plan *PlanBranch) {
	if plan.MovesUCIJSON == "" {
		plan.MovesUCIJSON = "[]"
	}
	if plan.MovesSANJSON == "" {
		plan.MovesSANJSON = "[]"
	}
	if plan.ResultJSON == "" {
		plan.ResultJSON = "{}"
	}
}

// ListPlanBranches returns plan_branches rows for gameID. When branchID is
// non-nil, only that branch's plans are returned. Rows are ordered by
// created_at ASC, then id ASC.
func (s *Store) ListPlanBranches(ctx context.Context, gameID string, branchID *string) ([]PlanBranch, error) {
	ctx = s.Context(ctx)

	query := model.Query[PlanBranch]().
		WhereEq("game_id", gameID).
		OrderBy("created_at").
		OrderBy("id")
	if branchID != nil {
		query = query.WhereEq("branch_id", *branchID)
	}

	return query.Get(ctx)
}

// EnforceMaxPlansPerGame deletes the oldest plan_branches rows for gameID when
// more than max plans exist. Oldest is by created_at ASC, tie-break id ASC.
func (s *Store) EnforceMaxPlansPerGame(ctx context.Context, gameID string, max int) error {
	if max <= 0 {
		return fmt.Errorf("coachstore: max plans must be positive")
	}
	ctx = s.Context(ctx)
	plans, err := s.ListPlanBranches(ctx, gameID, nil)
	if err != nil {
		return err
	}
	excess := len(plans) - max
	if excess <= 0 {
		return nil
	}
	for i := 0; i < excess; i++ {
		id := plans[i].ID
		_, err := db.Table("plan_branches").WhereEq("id", id).Delete(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}
