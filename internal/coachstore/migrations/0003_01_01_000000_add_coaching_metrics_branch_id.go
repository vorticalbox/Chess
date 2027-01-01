package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCoachingMetricsBranchID(ctx context.Context) error {
	return schema.Alter(ctx, "coaching_metrics", func(table *schema.Blueprint) {
		table.Text("branch_id").Default("main")
	})
}
