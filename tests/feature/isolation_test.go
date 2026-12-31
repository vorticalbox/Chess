package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/config"

	"github.com/vorticalbox/chess/tests"
)

func TestTestsUseInMemorySQLiteAndLeaveLocalDatabasesUntouched(t *testing.T) {
	appRoot, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}

	sqlitePath := filepath.Join(appRoot, "storage", "database.sqlite")
	coachDir := filepath.Join(appRoot, ".chess-coach")
	beforeSQLite := fileExists(sqlitePath)
	beforeCoach := fileExists(coachDir)

	client := tests.New(t)
	if got := config.From(client.Context()).Database.URL; got != "sqlite::memory:" {
		t.Fatalf("Database.URL = %q, want sqlite::memory:", got)
	}

	st := client.GetJSON("/api/status").AssertOK().JSON[map[string]any]()
	if path, _ := st["coach_db_path"].(string); path != ":memory:" {
		t.Fatalf("coach_db_path = %q, want :memory:", path)
	}
	client.GetJSON("/api/health").AssertOK()
	if res := client.Get("/"); res.Status == 200 {
		if !strings.Contains(res.Body, `"component":"Play"`) {
			t.Fatalf("GET / should render Inertia Play, body: %s", res.Body[:min(200, len(res.Body))])
		}
	}

	if fileExists(sqlitePath) != beforeSQLite {
		t.Fatalf("tests touched %s", sqlitePath)
	}
	if fileExists(coachDir) != beforeCoach {
		t.Fatalf("tests touched %s", coachDir)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}
