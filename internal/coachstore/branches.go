package coachstore

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// UpsertGameBranch inserts or updates a game_branches row identified by the
// composite key (game_id, id). Lookup, insert, and update always use both
// columns; model helpers keyed only on ID are never used.
func (s *Store) UpsertGameBranch(ctx context.Context, branch *GameBranch) error {
	if branch == nil {
		return fmt.Errorf("coachstore: upsert game branch: branch is nil")
	}

	ctx = s.Context(ctx)

	_, err := model.Query[GameBranch]().
		WhereEq("game_id", branch.GameID).
		WhereEq("id", branch.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	values := gameBranchValues(branch)
	if db.IsNotFound(err) {
		return db.Table("game_branches").Insert(ctx, values)
	}

	_, err = db.Table("game_branches").
		WhereEq("game_id", branch.GameID).
		WhereEq("id", branch.ID).
		Update(ctx, values)
	return err
}

// ListGameBranches returns every branch for gameID, including main, ordered
// by id.
func (s *Store) ListGameBranches(ctx context.Context, gameID string) ([]GameBranch, error) {
	ctx = s.Context(ctx)

	return model.Query[GameBranch]().
		WhereEq("game_id", gameID).
		OrderBy("id").
		Get(ctx)
}

// DeleteGameBranch removes a non-mainline branch for gameID. SQLite foreign
// keys cascade the delete to plan_branches and chat_messages anchored on
// that fork.
func (s *Store) DeleteGameBranch(ctx context.Context, gameID, branchID string) error {
	if branchID == MainBranchID {
		return fmt.Errorf("coachstore: cannot delete main branch")
	}

	ctx = s.Context(ctx)

	deleted, err := db.Table("game_branches").
		WhereEq("game_id", gameID).
		WhereEq("id", branchID).
		Delete(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return &db.NotFoundError{Table: "game_branches"}
	}
	return nil
}

func gameBranchValues(branch *GameBranch) db.Values {
	return db.Values{
		"game_id":             branch.GameID,
		"id":                  branch.ID,
		"parent_branch_id":    branch.ParentBranchID,
		"fork_ply":            branch.ForkPly,
		"label":               branch.Label,
		"start_fen":           branch.StartFEN,
		"root_moves_uci_json": branch.RootMovesUCIJSON,
		"history_json":        branch.HistoryJSON,
		"result":              branch.Result,
		"termination":         branch.Termination,
	}
}
