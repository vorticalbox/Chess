package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCoachTables(ctx context.Context) error {
	if err := schema.Create(ctx, "learner_profile", func(table *schema.Blueprint) {
		table.Integer("id").Primary()
		table.Integer("estimated_elo").Default(800)
		table.Float("rating_rd").Default(350.0)
		table.Integer("adaptive_enabled").Default(1)
		table.Text("target_level_json").Nullable()
		table.Integer("onboarding_completed").Default(0)
		table.Text("focus_summary_json").Nullable()
		table.Text("updated_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.Text("created_at")
		table.Text("updated_at")
		table.Text("human_color")
		table.Text("level_key")
		table.Integer("target_elo").Nullable()
		table.Text("status")
		table.Text("result").Nullable()
		table.Text("termination").Nullable()
		table.Text("active_branch_id").Default("main")
		table.Text("pgn_snapshot").Default("")

		table.Index("status", "updated_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "game_branches", func(table *schema.Blueprint) {
		table.Text("game_id")
		table.Text("id")
		table.Text("parent_branch_id").Nullable()
		table.Integer("fork_ply").Default(0)
		table.Text("label")
		table.Text("start_fen")
		table.Text("root_moves_uci_json")
		table.Text("history_json")

		table.Primary("game_id", "id")
		table.Foreign("game_id").References("games", "id").CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "plan_branches", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.Text("game_id")
		table.Text("branch_id")
		table.Integer("ply_index")
		table.Text("start_fen")
		table.Text("moves_uci_json")
		table.Text("moves_san_json")
		table.Text("note").Default("")
		table.Integer("holds")
		table.Integer("break_ply").Nullable()
		table.Text("result_json")
		table.Text("created_at")

		table.Foreign("game_id", "branch_id").
			References("game_branches", "game_id", "id").
			CascadeOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.Integer("id").AutoIncrement()
		table.Text("game_id")
		table.Text("branch_id").Default("main")
		table.Integer("ply_index").Default(0)
		table.Text("fen")
		table.Text("role")
		table.Text("content")
		table.Text("ui_actions_json").Default("[]")
		table.Integer("fallback").Default(0)
		table.Text("fallback_reason").Default("")
		table.Text("created_at")

		table.Foreign("game_id").References("games", "id").CascadeOnDelete()
		table.Foreign("game_id", "branch_id").
			References("game_branches", "game_id", "id").
			CascadeOnDelete()
		table.Index("game_id", "id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "coaching_metrics", func(table *schema.Blueprint) {
		table.Integer("id").AutoIncrement()
		table.Text("game_id")
		table.Text("created_at")
		table.Text("kind")
		table.Integer("ply").Nullable()
		table.Integer("loss_cp").Nullable()
		table.Text("grade_code").Nullable()
		table.Text("motif").Nullable()
		table.Text("detail_json").Default("{}")

		table.Foreign("game_id").References("games", "id").CascadeOnDelete()
		table.Index("game_id", "created_at")
		table.Index("created_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "lesson_progress", func(table *schema.Blueprint) {
		table.Text("lesson_id").Primary()
		table.Text("status").Default("not_started")
		table.Integer("attempts").Default(0)
		table.Text("completed_at").Nullable()
		table.Text("detail_json").Default("{}")
	}); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(ctx, `
INSERT INTO learner_profile (
	id, estimated_elo, rating_rd, adaptive_enabled,
	target_level_json, onboarding_completed, focus_summary_json, updated_at
) VALUES (?, ?, ?, ?, NULL, ?, NULL, ?)
ON CONFLICT(id) DO NOTHING
`, 1, 800, 350.0, 1, 0, now)
	return err
}
