package coachstore

import (
	"os"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"github.com/vorticalbox/chess/internal/coachstore/migrations"
)

func TestOpenCreatesSchemaAndSeedsProfile(t *testing.T) {
	path := isolatedTempDBPath(t)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected missing database file %s, stat err=%v", path, err)
	}

	store := openStore(t, Options{Path: path})
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Open did not create database file %s: %v", path, err)
	}

	ctx := store.Context(testContext())
	for _, table := range []string{
		"learner_profile",
		"games",
		"game_branches",
		"plan_branches",
		"chat_messages",
		"coaching_metrics",
		"lesson_progress",
		"migrations",
	} {
		ok, err := schema.HasTable(ctx, table)
		if err != nil {
			t.Fatalf("HasTable(%s): %v", table, err)
		}
		if !ok {
			t.Fatalf("HasTable(%s) = false, want true", table)
		}
	}

	if n := countRows[LearnerProfile](t, store); n != 1 {
		t.Fatalf("learner_profile row count = %d, want 1", n)
	}

	profile := mustGetProfile(t, store)
	assertProfileFields(t, profile, 800, 350.0, 1, 0, nil, nil)
	if profile.UpdatedAt == "" {
		t.Fatal("seeded learner_profile.updated_at is empty")
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	path := isolatedTempDBPath(t)
	store := openStore(t, Options{Path: path})

	mustCreateGame(t, store, &Game{
		ID:         "survive-reopen",
		HumanColor: "white",
		LevelKey:   "casual",
		CreatedAt:  "2026-01-01T00:00:00Z",
		UpdatedAt:  "2026-01-01T00:00:00Z",
	}, "")

	if err := store.Close(testContext()); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	reopened := reopenStore(t, path)
	ran, err := (db.Migrator{DB: reopened.conn, Migrations: migrations.All}).Migrate(reopened.Context(testContext()))
	if err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if ran != 0 {
		t.Fatalf("second Migrate applied %d migrations, want 0", ran)
	}
	if n := countRows[LearnerProfile](t, reopened); n != 1 {
		t.Fatalf("learner_profile row count after reopen = %d, want 1", n)
	}

	loaded := mustLoadGame(t, reopened, "survive-reopen")
	if loaded.Game.ID != "survive-reopen" {
		t.Fatalf("reopened game id = %q, want survive-reopen", loaded.Game.ID)
	}
	if loaded.Game.Status != GameStatusActive {
		t.Fatalf("reopened game status = %q, want %q", loaded.Game.Status, GameStatusActive)
	}
}
