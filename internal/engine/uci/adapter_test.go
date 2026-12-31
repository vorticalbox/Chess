package uci

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestExecAdapterHandshakeAndGo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fake engine is Unix-only")
	}

	path := writeFakeEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	min, max, ok := client.UCIEloRange()
	if !ok || min != 1320 || max != 3190 {
		t.Fatalf("UCIEloRange = (%d, %d, %v)", min, max, ok)
	}

	if err := client.PositionFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"); err != nil {
		t.Fatal(err)
	}
	result, err := client.Go(ctx, GoParams{Depth: 1})
	if err != nil {
		t.Fatalf("Go: %v", err)
	}
	if result.BestMove.Move != "e2e4" {
		t.Fatalf("bestmove = %q, want e2e4", result.BestMove.Move)
	}
	if len(result.Lines) == 0 || result.Lines[0].ScoreCP == nil || *result.Lines[0].ScoreCP != 20 {
		t.Fatalf("search lines = %#v", result.Lines)
	}
}

func TestNewExecAdapterRejectsEmptyPath(t *testing.T) {
	t.Parallel()
	if _, err := NewExecAdapter(""); err == nil {
		t.Fatal("NewExecAdapter(\"\") err = nil")
	}
}

func writeFakeEngine(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "fake-stockfish")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    uci)
      echo "id name ScriptFish"
      echo "option name UCI_Elo type spin default 1320 min 1320 max 3190"
      echo "uciok"
      ;;
    isready)
      echo "readyok"
      ;;
    go*)
      echo "info depth 1 multipv 1 score cp 20 nodes 10 pv e2e4"
      echo "bestmove e2e4"
      ;;
    quit)
      exit 0
      ;;
  esac
done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
