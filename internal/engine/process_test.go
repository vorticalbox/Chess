package engine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vorticalbox/chess/internal/engine/uci"
)

func TestEngineProcessRetriesOnceAfterEOF(t *testing.T) {
	logs := captureSlog(t)
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishOK)
		if n == 1 {
			fake.SetHandler(func(cmd string) {
				if cmd == "uci" || cmd == "isready" {
					replyHandshake(fake, cmd)
					return
				}
				_ = fake.Close()
			})
		}
	}, &starts)
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	err := proc.Do(context.Background(), searchOnce)
	if err != nil {
		t.Fatalf("Do after EOF: %v", err)
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2 (initial + one respawn)", starts.Load())
	}
	if !strings.Contains(logs.String(), "engine subprocess recovery") {
		t.Fatalf("missing slog recovery warning: %s", logs.String())
	}
}

func TestEngineProcessRetriesOnceAfterHang(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		if n == 1 {
			bindProcessFish(fake, processFishHang)
			return
		}
		bindProcessFish(fake, processFishOK)
	}, &starts)
	proc.defaultTimeout = 80 * time.Millisecond
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	err := proc.Do(context.Background(), searchOnce)
	if err != nil {
		t.Fatalf("Do after hang: %v", err)
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2", starts.Load())
	}
}

func TestEngineProcessRetriesOnceAfterBrokenPipe(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "opponent", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishOK)
	}, &starts)
	proc.startFn = func(ctx context.Context, path string) (*uci.Client, uci.Adapter, error) {
		n := int(starts.Add(1))
		fake := uci.NewFakeAdapter()
		bindProcessFish(fake, processFishOK)
		var adapter uci.Adapter = fake
		if n == 1 {
			adapter = &brokenPipeAdapter{Adapter: fake}
		}
		client := uci.NewClient(adapter)
		if err := client.Handshake(ctx); err != nil {
			_ = adapter.Close()
			_ = client.Close()
			return nil, nil, err
		}
		return client, adapter, nil
	}
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := proc.Do(context.Background(), searchOnce); err != nil {
		t.Fatalf("Do after broken pipe: %v", err)
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2", starts.Load())
	}
}

func TestEngineProcessDoesNotRetryTwice(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishHang)
	}, &starts)
	proc.defaultTimeout = 50 * time.Millisecond
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	err := proc.Do(context.Background(), searchOnce)
	if err == nil {
		t.Fatal("Do succeeded, want hang failure after one retry")
	}
	if starts.Load() != 2 {
		t.Fatalf("starts = %d, want 2 (no infinite respawn)", starts.Load())
	}
}

func TestEngineProcessReappliesOpponentConfigOnRespawn(t *testing.T) {
	var starts atomic.Int32
	var applied []OpponentConfig
	var mu sync.Mutex

	proc := newTestProcess(t, "opponent", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishOK)
		if n == 1 {
			inner := fake
			fake.SetHandler(func(cmd string) {
				if cmd == "uci" || cmd == "isready" {
					replyHandshake(inner, cmd)
					return
				}
				_ = inner.Close()
			})
		}
	}, &starts)
	proc.setRecoverHook(func(ctx context.Context, client *uci.Client, cfg *OpponentConfig) error {
		if cfg == nil {
			return nil
		}
		mu.Lock()
		applied = append(applied, *cfg)
		mu.Unlock()
		return client.SetOption("Skill Level", "3")
	})
	skill := 3
	proc.setLastOpponentConfig(OpponentConfig{Preset: "casual", Elo: 1100, SkillLevel: &skill, Depth: 5})
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := proc.Do(context.Background(), searchOnce); err != nil {
		t.Fatalf("Do: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(applied) != 2 {
		t.Fatalf("recover hook applications = %d, want 2 (start + respawn)", len(applied))
	}
	for i, cfg := range applied {
		if cfg.Preset != "casual" || cfg.Elo != 1100 || cfg.Depth != 5 {
			t.Fatalf("applied[%d] = %+v", i, cfg)
		}
		if cfg.SkillLevel == nil || *cfg.SkillLevel != 3 {
			t.Fatalf("applied[%d] skill = %v", i, cfg.SkillLevel)
		}
	}
}

func TestEngineProcessCloseIsIdempotentAndBlocksRespawn(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishOK)
	}, &starts)

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := proc.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := proc.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := proc.Do(context.Background(), searchOnce); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Do after Close = %v, want ErrEngineClosed", err)
	}
	if err := proc.Start(context.Background()); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Start after Close = %v, want ErrEngineClosed", err)
	}
	if starts.Load() != 1 {
		t.Fatalf("starts = %d, want 1 (no respawn after Close)", starts.Load())
	}
}

func TestEngineProcessAppliesDefaultDeadline(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishHang)
	}, &starts)
	proc.defaultTimeout = 60 * time.Millisecond
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	var sawDeadline atomic.Bool
	err := proc.Do(context.Background(), func(ctx context.Context, client *uci.Client) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("deadline-less caller context was not given a default deadline")
		} else {
			sawDeadline.Store(true)
		}
		return searchOnce(ctx, client)
	})
	if err == nil {
		t.Fatal("hanging call with default deadline succeeded")
	}
	if !sawDeadline.Load() {
		t.Fatal("default deadline was not observed")
	}
}

func TestEngineProcessHonorsCallerDeadline(t *testing.T) {
	var starts atomic.Int32
	proc := newTestProcess(t, "analysis", func(n int, fake *uci.FakeAdapter) {
		bindProcessFish(fake, processFishOK)
	}, &starts)
	t.Cleanup(func() { _ = proc.Close() })

	if err := proc.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := proc.Do(ctx, func(callCtx context.Context, client *uci.Client) error {
		deadline, ok := callCtx.Deadline()
		if !ok {
			t.Fatal("caller deadline was dropped")
		}
		if time.Until(deadline) > 2*time.Second {
			t.Fatalf("deadline extended beyond caller timeout: %v", time.Until(deadline))
		}
		return searchOnce(callCtx, client)
	}); err != nil {
		t.Fatalf("Do: %v", err)
	}
}

type processFishMode int

const (
	processFishOK processFishMode = iota
	processFishHang
)

func newTestProcess(t *testing.T, role string, setup func(n int, fake *uci.FakeAdapter), starts *atomic.Int32) *engineProcess {
	t.Helper()
	proc := newEngineProcess("fake-stockfish", role)
	proc.killTimeout = engineKillTimeout
	proc.startFn = func(ctx context.Context, path string) (*uci.Client, uci.Adapter, error) {
		n := int(starts.Add(1))
		fake := uci.NewFakeAdapter()
		setup(n, fake)
		client := uci.NewClient(fake)
		if err := client.Handshake(ctx); err != nil {
			_ = fake.Close()
			_ = client.Close()
			return nil, nil, err
		}
		return client, fake, nil
	}
	return proc
}

func searchOnce(ctx context.Context, client *uci.Client) error {
	if err := client.PositionFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"); err != nil {
		return err
	}
	_, err := client.Go(ctx, uci.GoParams{Nodes: 1})
	return err
}

func bindProcessFish(fake *uci.FakeAdapter, mode processFishMode) {
	fake.SetHandler(func(cmd string) {
		switch {
		case cmd == "uci" || cmd == "isready":
			replyHandshake(fake, cmd)
		case strings.HasPrefix(cmd, "go"):
			if mode == processFishHang {
				return
			}
			fake.Push(
				"info depth 1 multipv 1 score cp 20 nodes 1 pv e2e4",
				"bestmove e2e4",
			)
		case cmd == "stop":
			if mode == processFishHang {
				return
			}
			fake.Push("bestmove e2e4")
		}
	})
}

func replyHandshake(fake *uci.FakeAdapter, cmd string) {
	if cmd == "uci" {
		fake.Push(
			"id name ProcessFish",
			"option name UCI_Elo type spin default 1320 min 1320 max 3190",
			"uciok",
		)
		return
	}
	fake.Push("readyok")
}

func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

type brokenPipeAdapter struct {
	uci.Adapter
	searches atomic.Int32
}

func (a *brokenPipeAdapter) Send(cmd string) error {
	if strings.HasPrefix(cmd, "go") && a.searches.Add(1) == 1 {
		return io.ErrClosedPipe
	}
	return a.Adapter.Send(cmd)
}
