package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGameBranchOutcome(ctx context.Context) error {
	return schema.Alter(ctx, "game_branches", func(table *schema.Blueprint) {
		table.Text("result").Nullable()
		table.Text("termination").Nullable()
	})
}