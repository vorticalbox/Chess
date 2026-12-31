package coachstore

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	// DefaultDBPath is the CHESS_COACH_DB fallback, relative to BasePath.
	DefaultDBPath = ".chess-coach/coach.db"
	// MemoryPath opens a private in-memory SQLite database.
	MemoryPath = ":memory:"
)

// Options configures CoachStore.Open. An empty Path uses DefaultDBPath.
// Relative paths resolve against BasePath.
type Options struct {
	Path     string
	BasePath string
}

// ResolvePath returns the SQLite path Open will use. Empty Path becomes
// DefaultDBPath. MemoryPath stays MemoryPath. Relative file paths join
// BasePath when BasePath is set; absolute paths are returned unchanged.
func ResolvePath(path, basePath string) string {
	if path == "" {
		path = DefaultDBPath
	}
	if path == MemoryPath {
		return MemoryPath
	}
	if filepath.IsAbs(path) || basePath == "" {
		return path
	}
	return filepath.Join(basePath, path)
}

func sqliteURL(path string) string {
	return "sqlite:" + path
}

func ensureParentDir(path string) error {
	if path == MemoryPath {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("coachstore: create database directory %s: %w", dir, err)
	}
	return nil
}
