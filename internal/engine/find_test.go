package engine

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFindStockfishExplicitWins(t *testing.T) {
	isolateDiscovery(t)

	explicit := writeFakeEngine(t, filepath.Join(t.TempDir(), "explicit-stockfish"))
	envPath := writeFakeEngine(t, filepath.Join(t.TempDir(), "env-stockfish"))
	t.Setenv("STOCKFISH", envPath)

	got, err := FindStockfish(explicit)
	if err != nil {
		t.Fatalf("FindStockfish(explicit): %v", err)
	}
	assertSamePath(t, got, explicit)
}

func TestFindStockfishUsesSTOCKFISHEnv(t *testing.T) {
	isolateDiscovery(t)

	envPath := writeFakeEngine(t, filepath.Join(t.TempDir(), "env-stockfish"))
	t.Setenv("STOCKFISH", envPath)

	got, err := FindStockfish("")
	if err != nil {
		t.Fatalf("FindStockfish(\"\"): %v", err)
	}
	assertSamePath(t, got, envPath)
}

func TestFindStockfishProjectRootEnginesWhenCWDIsElsewhere(t *testing.T) {
	isolateDiscovery(t)

	root := moduleRootForTest(t)
	enginePath := writeFakeEngine(t, filepath.Join(root, "engines", projectEngineName()))
	t.Cleanup(func() {
		_ = os.Remove(enginePath)
	})

	t.Chdir(t.TempDir())

	got, err := FindStockfish("")
	if err != nil {
		t.Fatalf("FindStockfish from outside the module: %v", err)
	}
	assertSamePath(t, got, enginePath)
}

func TestFindStockfishIgnoresCWDRelativeEnginesDecoy(t *testing.T) {
	isolateDiscovery(t)

	cwd := t.TempDir()
	decoy := writeFakeEngine(t, filepath.Join(cwd, "engines", projectEngineName()))
	t.Chdir(cwd)

	got, err := FindStockfish("")
	if err == nil {
		if samePath(got, decoy) {
			t.Fatalf("FindStockfish used CWD-relative decoy %s", decoy)
		}
		t.Fatalf("FindStockfish succeeded with %s; CWD decoy must be ignored and no other binary should resolve", got)
	}
	if samePath(got, decoy) {
		t.Fatalf("FindStockfish returned CWD-relative decoy %s", decoy)
	}
}

func TestFindStockfishMissingBinaryErrorMentionsInstallAndSTOCKFISH(t *testing.T) {
	isolateDiscovery(t)
	t.Chdir(t.TempDir())

	got, err := FindStockfish("")
	if err == nil {
		t.Fatalf("FindStockfish succeeded with %s, want missing-binary error", got)
	}
	msg := err.Error()
	if !strings.Contains(msg, "STOCKFISH") {
		t.Fatalf("missing-binary error %q does not mention STOCKFISH", msg)
	}
	lower := strings.ToLower(msg)
	if !strings.Contains(lower, "install") {
		t.Fatalf("missing-binary error %q does not mention install", msg)
	}
}

func TestFindStockfishDoesNotConsultUsrGamesUnlessGiven(t *testing.T) {
	isolateDiscovery(t)
	t.Chdir(t.TempDir())

	const usrGames = "/usr/games/stockfish"
	if _, err := os.Stat(usrGames); err != nil {
		t.Skip("/usr/games/stockfish is not present on this machine")
	}

	got, err := FindStockfish("")
	if err == nil {
		t.Fatalf("FindStockfish found %s without explicit path or STOCKFISH; must not consult %s", got, usrGames)
	}

	got, err = FindStockfish(usrGames)
	if err != nil {
		t.Fatalf("FindStockfish(%q): %v", usrGames, err)
	}
	assertSamePath(t, got, usrGames)

	t.Setenv("STOCKFISH", usrGames)
	got, err = FindStockfish("")
	if err != nil {
		t.Fatalf("FindStockfish with STOCKFISH=%s: %v", usrGames, err)
	}
	assertSamePath(t, got, usrGames)
}

func isolateDiscovery(t *testing.T) {
	t.Helper()
	t.Setenv("STOCKFISH", "")
	t.Setenv("PATH", t.TempDir())
	hideProjectEngines(t)
}

func hideProjectEngines(t *testing.T) {
	t.Helper()
	root := moduleRootForTest(t)
	for _, name := range []string{"stockfish", "stockfish.exe"} {
		path := filepath.Join(root, "engines", name)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			continue
		}
		hidden := path + ".find-test-hidden"
		if err := os.Rename(path, hidden); err != nil {
			t.Fatalf("hide %s: %v", path, err)
		}
		t.Cleanup(func() {
			_ = os.Rename(hidden, path)
		})
	}
}

func moduleRootForTest(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	for {
		mod := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(mod)
		if err == nil && strings.Contains(string(data), "module github.com/vorticalbox/chess") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate module root from find_test.go")
		}
		dir = parent
	}
}

func writeFakeEngine(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fake engine %s: %v", path, err)
	}
	return path
}

func projectEngineName() string {
	if runtime.GOOS == "windows" {
		return "stockfish.exe"
	}
	return "stockfish"
}

func assertSamePath(t *testing.T, got, want string) {
	t.Helper()
	if !samePath(got, want) {
		t.Fatalf("FindStockfish path = %q, want %q", got, want)
	}
}

func samePath(got, want string) bool {
	gotAbs, errGot := filepath.Abs(got)
	wantAbs, errWant := filepath.Abs(want)
	if errGot != nil || errWant != nil {
		return filepath.Clean(got) == filepath.Clean(want)
	}
	gotEval, errGot := filepath.EvalSymlinks(gotAbs)
	wantEval, errWant := filepath.EvalSymlinks(wantAbs)
	if errGot == nil && errWant == nil {
		return gotEval == wantEval
	}
	return gotAbs == wantAbs
}
