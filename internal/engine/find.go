package engine

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const chessModulePath = "github.com/vorticalbox/chess"

// findSourceDir is the compile-time directory of find.go. Tests that chdir
// outside the module still resolve <moduleRoot>/engines from this path.
var findSourceDir string

func init() {
	_, file, _, ok := runtime.Caller(0)
	if ok {
		findSourceDir = filepath.Dir(file)
	}
}

// FindStockfish resolves a usable Stockfish binary.
//
// Search order:
//  1. non-empty explicit argument
//  2. STOCKFISH environment variable
//  3. <moduleRoot>/engines/stockfish (stockfish.exe on Windows)
//  4. exec.LookPath("stockfish")
//
// The module root is the directory whose go.mod declares
// github.com/vorticalbox/chess. Discovery walks up from the process CWD,
// then from the compile-time directory of this file when CWD is outside
// the module. It does not search ./engines relative to CWD and does not
// consult /usr/games/stockfish unless that path is supplied via explicit
// or STOCKFISH.
func FindStockfish(explicit string) (string, error) {
	if path := strings.TrimSpace(explicit); path != "" {
		resolved, err := usableExecutable(path)
		if err != nil {
			return "", fmt.Errorf("stockfish binary not found at explicit path %q: %w; install Stockfish or set STOCKFISH to a usable binary", path, err)
		}
		return resolved, nil
	}

	if path := strings.TrimSpace(os.Getenv("STOCKFISH")); path != "" {
		resolved, err := usableExecutable(path)
		if err != nil {
			return "", fmt.Errorf("stockfish binary not found at STOCKFISH=%q: %w; install Stockfish or set STOCKFISH to a usable binary", path, err)
		}
		return resolved, nil
	}

	if root, ok := findModuleRoot(); ok {
		for _, candidate := range projectEngineCandidates(root) {
			if resolved, err := usableExecutable(candidate); err == nil {
				return resolved, nil
			}
		}
	}

	if resolved, err := exec.LookPath("stockfish"); err == nil {
		if abs, absErr := usableExecutable(resolved); absErr == nil {
			return abs, nil
		}
	}

	return "", fmt.Errorf("stockfish binary not found: install Stockfish and put it on PATH, place it at engines/stockfish under the project root, or set STOCKFISH to the binary path")
}

func projectEngineCandidates(root string) []string {
	dir := filepath.Join(root, "engines")
	if runtime.GOOS == "windows" {
		return []string{
			filepath.Join(dir, "stockfish.exe"),
			filepath.Join(dir, "stockfish"),
		}
	}
	return []string{filepath.Join(dir, "stockfish")}
}

func findModuleRoot() (string, bool) {
	if cwd, err := os.Getwd(); err == nil {
		if root, ok := walkToModuleRoot(cwd); ok {
			return root, true
		}
	}
	if findSourceDir != "" {
		if root, ok := walkToModuleRoot(findSourceDir); ok {
			return root, true
		}
	}
	return "", false
}

func walkToModuleRoot(start string) (string, bool) {
	dir := start
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && isChessModule(data) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func isChessModule(goMod []byte) bool {
	for _, line := range strings.Split(string(goMod), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")) == chessModulePath
		}
	}
	return false
}

func usableExecutable(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s is a directory", abs)
	}
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		return "", fmt.Errorf("%s is not executable", abs)
	}
	return abs, nil
}
