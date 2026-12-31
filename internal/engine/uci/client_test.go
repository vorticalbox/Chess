package uci

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestClientHandshakeAndSearch(t *testing.T) {
	t.Parallel()

	fake := NewFakeAdapter()
	bindStockfish(fake, false)
	client := NewClient(fake)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	if err := client.Handshake(ctx); err != nil {
		t.Fatalf("Handshake: %v", err)
	}
	min, max, ok := client.UCIEloRange()
	if !ok || min != 1320 || max != 3190 {
		t.Fatalf("UCIEloRange = (%d, %d, %v), want (1320, 3190, true)", min, max, ok)
	}
	if got := client.HandshakeInfo().Name; got != "FakeFish 1" {
		t.Fatalf("engine name = %q, want FakeFish 1", got)
	}

	if err := client.SetOption("MultiPV", "3"); err != nil {
		t.Fatalf("SetOption: %v", err)
	}
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	if err := client.PositionFEN(fen); err != nil {
		t.Fatalf("PositionFEN: %v", err)
	}

	result, err := client.Go(ctx, GoParams{
		Nodes:       35000,
		SearchMoves: []string{"e2e4", "d2d4"},
	})
	if err != nil {
		t.Fatalf("Go: %v", err)
	}
	if result.BestMove.Move != "e2e4" {
		t.Fatalf("bestmove = %q, want e2e4", result.BestMove.Move)
	}
	if len(result.Lines) != 3 {
		t.Fatalf("MultiPV lines = %d, want 3", len(result.Lines))
	}
	if result.Lines[0].MultiPV != 1 || result.Lines[1].MultiPV != 2 || result.Lines[2].MultiPV != 3 {
		t.Fatalf("MultiPV order = %#v", result.Lines)
	}
	if result.Lines[1].Bound != BoundLower {
		t.Fatalf("line 2 bound = %q, want lower", result.Lines[1].Bound)
	}

	cmds := fake.Commands()
	wantPrefix := []string{
		"uci",
		"isready",
		"setoption name MultiPV value 3",
		"position fen " + fen,
		"go nodes 35000 searchmoves e2e4 d2d4",
	}
	if len(cmds) < len(wantPrefix) {
		t.Fatalf("commands = %v, want prefix %v", cmds, wantPrefix)
	}
	for i, want := range wantPrefix {
		if cmds[i] != want {
			t.Fatalf("command[%d] = %q, want %q (all=%v)", i, cmds[i], want, cmds)
		}
	}
}

func TestClientGoFormatsDepthAndMovetime(t *testing.T) {
	t.Parallel()

	fake := NewFakeAdapter()
	bindStockfish(fake, false)
	client := NewClient(fake)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	if err := client.Handshake(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Go(ctx, GoParams{Depth: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Go(ctx, GoParams{MoveTime: 250 * time.Millisecond}); err != nil {
		t.Fatal(err)
	}

	cmds := fake.Commands()
	if !containsCmd(cmds, "go depth 5") {
		t.Fatalf("missing go depth 5 in %v", cmds)
	}
	if !containsCmd(cmds, "go movetime 250") {
		t.Fatalf("missing go movetime 250 in %v", cmds)
	}
}

func TestClientGoSendsStopOnCancel(t *testing.T) {
	t.Parallel()

	fake := NewFakeAdapter()
	bindStockfish(fake, true)
	client := NewClient(fake)
	t.Cleanup(func() { _ = client.Close() })

	if err := client.Handshake(context.Background()); err != nil {
		t.Fatal(err)
	}

	searchCtx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if containsCmd(fake.Commands(), "go nodes 1000") {
				cancel()
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
	}()

	result, err := client.Go(searchCtx, GoParams{Nodes: 1000})
	wg.Wait()
	if err != nil {
		t.Fatalf("Go after cancel: %v", err)
	}
	if result.BestMove.Move != "e2e4" {
		t.Fatalf("bestmove = %q, want e2e4", result.BestMove.Move)
	}
	if !containsCmd(fake.Commands(), "stop") {
		t.Fatalf("commands = %v, want stop after ctx cancel", fake.Commands())
	}
}

func TestClientGoAlreadyCancelled(t *testing.T) {
	t.Parallel()

	fake := NewFakeAdapter()
	bindStockfish(fake, false)
	client := NewClient(fake)
	t.Cleanup(func() { _ = client.Close() })

	if err := client.Handshake(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Go(ctx, GoParams{Depth: 1}); err == nil {
		t.Fatal("Go with cancelled ctx: err = nil")
	}
	if containsCmd(fake.Commands(), "go depth 1") {
		t.Fatalf("cancelled Go still sent search: %v", fake.Commands())
	}
}

func TestClientCloseIdempotent(t *testing.T) {
	t.Parallel()

	fake := NewFakeAdapter()
	bindStockfish(fake, false)
	client := NewClient(fake)
	if err := client.Handshake(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := client.SetOption("Threads", "1"); err != ErrClosed {
		t.Fatalf("SetOption after Close = %v, want ErrClosed", err)
	}
}

func bindStockfish(fake *FakeAdapter, hangUntilStop bool) {
	fake.SetHandler(func(cmd string) {
		switch {
		case cmd == "uci":
			fake.Push(
				"id name FakeFish 1",
				"id author test",
				"option name UCI_Elo type spin default 1320 min 1320 max 3190",
				"option name MultiPV type spin default 1 min 1 max 256",
				"uciok",
			)
		case cmd == "isready":
			fake.Push("readyok")
		case strings.HasPrefix(cmd, "go"):
			if hangUntilStop {
				return
			}
			fake.Push(
				"info depth 1 multipv 1 score cp 20 nodes 20 pv e2e4 e7e5",
				"info depth 1 multipv 2 score cp 10 lowerbound nodes 20 pv d2d4 d7d5",
				"info depth 1 multipv 3 score cp 5 upperbound nodes 20 pv g1f3 g8f6",
				"bestmove e2e4 ponder e7e5",
			)
		case cmd == "stop":
			fake.Push("bestmove e2e4 ponder e7e5")
		}
	})
}

func containsCmd(cmds []string, want string) bool {
	for _, cmd := range cmds {
		if cmd == want {
			return true
		}
	}
	return false
}
