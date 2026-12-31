package coachstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/config"
)

type fileSnapshot struct {
	exists  bool
	size    int64
	modTime time.Time
}

func TestHelpersNeverOpenRealDatabases(t *testing.T) {
	root := moduleRoot(t)
	coachDir := filepath.Join(root, ".chess-coach")
	coachDB := filepath.Join(root, DefaultDBPath)
	appDB := filepath.Join(root, "storage", "database.sqlite")

	beforeCoachDir := snapshotPath(t, coachDir)
	beforeCoachDB := snapshotPath(t, coachDB)
	beforeAppDB := snapshotPath(t, appDB)

	memory := openMemoryStore(t)
	fileStore, filePath := openTestStoreWithPath(t)

	if filePath == MemoryPath {
		t.Fatal("openTestStore resolved :memory:, want a temp file path")
	}
	if !filepath.IsAbs(filePath) {
		t.Fatalf("openTestStore path %q is not absolute", filePath)
	}
	if !isUnderTempDir(filePath) {
		t.Fatalf("openTestStore path %q is not inside the process temp dir %s", filePath, os.TempDir())
	}
	assertIsolatedCoachPath(t, filePath)
	assertIsolatedCoachPath(t, MemoryPath)

	mustCreateGame(t, memory, &Game{
		ID:         "iso-memory",
		HumanColor: "white",
		LevelKey:   "casual",
	}, "")
	mustCreateGame(t, fileStore, &Game{
		ID:         "iso-file",
		HumanColor: "black",
		LevelKey:   "casual",
	}, "")

	if err := memory.Close(testContext()); err != nil {
		t.Fatalf("close memory store: %v", err)
	}
	if err := fileStore.Close(testContext()); err != nil {
		t.Fatalf("close file store: %v", err)
	}

	assertSnapshotUnchanged(t, coachDir, beforeCoachDir)
	assertSnapshotUnchanged(t, coachDB, beforeCoachDB)
	assertSnapshotUnchanged(t, appDB, beforeAppDB)
}

func TestOpenFromEnvUsesTempOverride(t *testing.T) {
	root := moduleRoot(t)
	path := isolatedTempDBPath(t)
	assertIsolatedCoachPath(t, path)

	env := config.NewEnv(map[string]string{
		"CHESS_COACH_DB": path,
	})
	store, err := OpenFromEnv(env, root)
	if err != nil {
		t.Fatalf("OpenFromEnv temp override: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(testContext()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("OpenFromEnv did not create temp override db %s: %v", path, err)
	}

	mustCreateGame(t, store, &Game{
		ID:         "env-override",
		HumanColor: "white",
		LevelKey:   "casual",
	}, "")
	loaded := mustLoadGame(t, store, "env-override")
	if loaded.Game.ID != "env-override" {
		t.Fatalf("loaded game id = %q, want env-override", loaded.Game.ID)
	}

	defaultPath := filepath.Join(root, DefaultDBPath)
	if path == defaultPath {
		t.Fatal("temp override resolved to the default coach db path")
	}
}

func snapshotPath(t *testing.T, path string) fileSnapshot {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fileSnapshot{}
		}
		t.Fatalf("stat %s: %v", path, err)
	}
	return fileSnapshot{exists: true, size: info.Size(), modTime: info.ModTime()}
}

func assertSnapshotUnchanged(t *testing.T, path string, before fileSnapshot) {
	t.Helper()
	after := snapshotPath(t, path)
	if after.exists != before.exists {
		t.Fatalf("%s existence changed: before=%v after=%v", path, before.exists, after.exists)
	}
	if !before.exists {
		return
	}
	if after.size != before.size {
		t.Fatalf("%s size changed: before=%d after=%d", path, before.size, after.size)
	}
	if !after.modTime.Equal(before.modTime) {
		t.Fatalf("%s mtime changed: before=%s after=%s", path, before.modTime, after.modTime)
	}
}

func isUnderTempDir(path string) bool {
	clean := filepath.Clean(path)
	tmp := filepath.Clean(os.TempDir())
	return isPathInside(clean, tmp)
}
