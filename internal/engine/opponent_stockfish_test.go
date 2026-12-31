package engine

import (
	"context"
	"errors"
	"math/rand"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine/uci"
)

func TestStockfishOpponentEngineImplementsInterface(t *testing.T) {
	var _ OpponentEngine = (*StockfishOpponentEngine)(nil)
}

func TestStockfishOpponentPresetOptionApplication(t *testing.T) {
	cases := []struct {
		preset    string
		wantSkill string
		wantLimit string
		wantElo   string
		wantMulti string
		wantGo    string
		wantSoft  bool
	}{
		{preset: "beginner", wantSkill: "0", wantLimit: "false", wantMulti: "4", wantGo: "go depth 1", wantSoft: true},
		{preset: "casual", wantSkill: "3", wantLimit: "false", wantMulti: "1", wantGo: "go depth 5"},
		{preset: "club", wantSkill: "20", wantLimit: "true", wantElo: "1450", wantMulti: "1", wantGo: "go nodes 35000"},
		{preset: "intermediate", wantSkill: "20", wantLimit: "true", wantElo: "1650", wantMulti: "1", wantGo: "go nodes 35000"},
		{preset: "advanced", wantSkill: "20", wantLimit: "true", wantElo: "1900", wantMulti: "1", wantGo: "go nodes 35000"},
		{preset: "master", wantSkill: "20", wantLimit: "true", wantElo: "2200", wantMulti: "1", wantGo: "go nodes 35000"},
		{preset: "max", wantSkill: "20", wantLimit: "false", wantMulti: "1", wantGo: "go nodes 250000"},
	}

	for _, tc := range cases {
		t.Run(tc.preset, func(t *testing.T) {
			eng, adapters := newFakeStockfishOpponent(t, opponentFishOK)
			t.Cleanup(func() { _ = eng.Close() })

			cfg, err := PresetConfig(tc.preset)
			if err != nil {
				t.Fatalf("PresetConfig: %v", err)
			}
			if cfg.SoftPick != tc.wantSoft {
				t.Fatalf("preset SoftPick = %v, want %v", cfg.SoftPick, tc.wantSoft)
			}

			ctx := context.Background()
			if err := eng.Configure(ctx, cfg); err != nil {
				t.Fatalf("Configure: %v", err)
			}

			pos := chess.StartingPosition()
			before := pos.FEN()
			got, err := eng.PlayMove(ctx, pos, nil)
			if err != nil {
				t.Fatalf("PlayMove: %v", err)
			}
			if pos.FEN() != before {
				t.Fatal("PlayMove mutated caller position")
			}
			assertLegalOpponentMove(t, pos, got)

			cmds := adapters.commands()
			assertHasCmd(t, cmds, "setoption name Skill Level value "+tc.wantSkill)
			assertHasCmd(t, cmds, "setoption name UCI_LimitStrength value "+tc.wantLimit)
			assertHasCmd(t, cmds, "setoption name MultiPV value "+tc.wantMulti)
			assertHasCmd(t, cmds, tc.wantGo)
			if tc.wantElo != "" {
				assertHasCmd(t, cmds, "setoption name UCI_Elo value "+tc.wantElo)
			} else if hasCmdPrefix(cmds, "setoption name UCI_Elo value ") {
				t.Fatalf("preset %s sent UCI_Elo: %v", tc.preset, cmds)
			}
			if tc.preset == "casual" && cfg.SoftPick {
				t.Fatal("casual must not enable SoftPick")
			}
		})
	}
}

func TestStockfishOpponentClampsUCIEloToHandshakeRange(t *testing.T) {
	eng, adapters := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = eng.Close() })

	low := OpponentConfig{UCILimitStrength: true, UCIElo: 800, Depth: 1}
	if err := eng.Configure(context.Background(), low); err != nil {
		t.Fatalf("Configure low: %v", err)
	}
	assertHasCmd(t, adapters.commands(), "setoption name UCI_Elo value 1320")

	high := OpponentConfig{UCILimitStrength: true, UCIElo: 4000, Depth: 1}
	if err := eng.Configure(context.Background(), high); err != nil {
		t.Fatalf("Configure high: %v", err)
	}
	assertHasCmd(t, adapters.commands(), "setoption name UCI_Elo value 3190")
}

func TestStockfishOpponentCustomMultiPVAndTemperatureCP(t *testing.T) {
	eng, adapters := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = eng.Close() })

	skill := 1
	cfg := OpponentConfig{
		SkillLevel:    &skill,
		Depth:         1,
		MultiPV:       3,
		SoftPick:      true,
		TemperatureCP: 80,
	}
	ctx := context.Background()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	pos := chess.StartingPosition()
	before := pos.FEN()
	got, err := eng.PlayMove(ctx, pos, &cfg)
	if err != nil {
		t.Fatalf("PlayMove: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("custom PlayMove mutated caller position")
	}
	assertLegalOpponentMove(t, pos, got)

	cmds := adapters.commands()
	assertHasCmd(t, cmds, "setoption name Skill Level value 1")
	assertHasCmd(t, cmds, "setoption name MultiPV value 3")
	assertHasCmd(t, cmds, "go depth 1")

	uciMove, err := chess.UCI().Encode(pos, *got.Move)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	switch uciMove {
	case "e2e4", "d2d4", "g1f3":
	default:
		t.Fatalf("soft-pick move %s not in MultiPV candidates", uciMove)
	}
}

func TestSoftPickSamplerUsesTemperatureCP(t *testing.T) {
	cands := []softPickCandidate{
		{uci: "e2e4", score: CPScore(40)},
		{uci: "d2d4", score: CPScore(0)},
		{uci: "g1f3", score: CPScore(-20)},
	}

	cold := countSoftPicks(t, cands, 1, 400)
	hot := countSoftPicks(t, cands, 400, 400)
	if cold["e2e4"] <= hot["e2e4"] {
		t.Fatalf("low TemperatureCP should concentrate on the best move: cold=%v hot=%v", cold, hot)
	}
	if hot["d2d4"]+hot["g1f3"] <= cold["d2d4"]+cold["g1f3"] {
		t.Fatalf("high TemperatureCP should flatten weights: cold=%v hot=%v", cold, hot)
	}

	zeroTemp, err := sampleSoftPick(cands, 0, rand.New(rand.NewSource(7)))
	if err != nil {
		t.Fatalf("sampleSoftPick default temp: %v", err)
	}
	defaultTemp, err := sampleSoftPick(cands, DefaultSoftPickTemperatureCP, rand.New(rand.NewSource(7)))
	if err != nil {
		t.Fatalf("sampleSoftPick 50: %v", err)
	}
	if zeroTemp.uci != defaultTemp.uci {
		t.Fatalf("TemperatureCP<=0 used %s, want default %d to pick %s", zeroTemp.uci, DefaultSoftPickTemperatureCP, defaultTemp.uci)
	}
}

func TestSoftPickPrefersNonMateInOneCandidates(t *testing.T) {
	cands := []softPickCandidate{
		{uci: "e2e4", score: MateScore(-1)},
		{uci: "d2d4", score: CPScore(-30)},
		{uci: "g1f3", score: CPScore(-40)},
	}
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 40; i++ {
		got, err := sampleSoftPick(cands, 50, rng)
		if err != nil {
			t.Fatalf("sampleSoftPick: %v", err)
		}
		if got.uci == "e2e4" {
			t.Fatal("soft pick selected a mate-in-1 loss while safer candidates existed")
		}
	}
}

func TestStockfishOpponentPlayMoveNilUsesLastConfigure(t *testing.T) {
	eng, adapters := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = eng.Close() })

	cfg, err := PresetConfig("casual")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if _, err := eng.PlayMove(ctx, chess.StartingPosition(), nil); err != nil {
		t.Fatalf("PlayMove nil cfg: %v", err)
	}
	assertHasCmd(t, adapters.commands(), "setoption name Skill Level value 3")
	assertHasCmd(t, adapters.commands(), "go depth 5")
}

func TestStockfishOpponentDoesNotMutateCallerPosition(t *testing.T) {
	eng, _ := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = eng.Close() })

	pos := chess.StartingPosition()
	before := pos.FEN()
	cfg, err := PresetConfig("beginner")
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Configure(context.Background(), cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if _, err := eng.PlayMove(context.Background(), pos, nil); err != nil {
		t.Fatalf("PlayMove: %v", err)
	}
	if pos.FEN() != before {
		t.Fatalf("caller FEN changed: %s -> %s", before, pos.FEN())
	}
}

func TestStockfishOpponentCloseBlocksRespawn(t *testing.T) {
	eng, adapters := newFakeStockfishOpponent(t, opponentFishOK)
	cfg, err := PresetConfig("casual")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if err := eng.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := eng.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	starts := adapters.starts.Load()
	if _, err := eng.PlayMove(ctx, chess.StartingPosition(), nil); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("PlayMove after Close = %v, want ErrEngineClosed", err)
	}
	if err := eng.Configure(ctx, cfg); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("Configure after Close = %v, want ErrEngineClosed", err)
	}
	if adapters.starts.Load() != starts {
		t.Fatalf("respawned after Close: starts %d -> %d", starts, adapters.starts.Load())
	}
}

func TestStockfishOpponentReappliesConfigOnRecovery(t *testing.T) {
	eng, adapters := newFakeStockfishOpponent(t, opponentFishCrashFirstGo)
	t.Cleanup(func() { _ = eng.Close() })

	cfg, err := PresetConfig("casual")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	got, err := eng.PlayMove(ctx, chess.StartingPosition(), nil)
	if err != nil {
		t.Fatalf("PlayMove after crash: %v", err)
	}
	assertLegalOpponentMove(t, chess.StartingPosition(), got)
	if adapters.starts.Load() < 2 {
		t.Fatalf("starts = %d, want respawn", adapters.starts.Load())
	}

	respawn := adapters.latest()
	if respawn == nil {
		t.Fatal("missing respawn adapter")
	}
	cmds := respawn.Commands()
	assertHasCmd(t, cmds, "setoption name Skill Level value 3")
	assertHasCmd(t, cmds, "setoption name UCI_LimitStrength value false")
	assertHasCmd(t, cmds, "go depth 5")
}

func TestStockfishOpponentPlayMoveIntegration(t *testing.T) {
	path := requireStockfish(t)
	eng := NewStockfishOpponentEngine(path)
	t.Cleanup(func() { _ = eng.Close() })

	cfg, err := PresetConfig("casual")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	pos := chess.StartingPosition()
	before := pos.FEN()
	got, err := eng.PlayMove(ctx, pos, nil)
	if err != nil {
		t.Fatalf("PlayMove: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("integration PlayMove mutated caller position")
	}
	assertLegalOpponentMove(t, pos, got)
	if got.ScoreWhite == nil {
		t.Fatal("ScoreWhite missing")
	}
	if got.ScoreWhite.CP == nil && got.ScoreWhite.Mate == nil {
		t.Fatal("ScoreWhite has neither CP nor Mate")
	}
}

func TestStockfishOpponentBeginnerSoftPickIntegration(t *testing.T) {
	path := requireStockfish(t)
	eng := NewStockfishOpponentEngine(path)
	t.Cleanup(func() { _ = eng.Close() })

	cfg, err := PresetConfig("beginner")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := eng.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	pos := chess.StartingPosition()
	got, err := eng.PlayMove(ctx, pos, nil)
	if err != nil {
		t.Fatalf("PlayMove: %v", err)
	}
	assertLegalOpponentMove(t, pos, got)
}

type opponentFishMode int

const (
	opponentFishOK opponentFishMode = iota
	opponentFishCrashFirstGo
)

type fakeOpponentAdapters struct {
	mu      sync.Mutex
	starts  atomic.Int32
	fakes   []*uci.FakeAdapter
	crashGo atomic.Bool
}

func (a *fakeOpponentAdapters) commands() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, fake := range a.fakes {
		out = append(out, fake.Commands()...)
	}
	return out
}

func (a *fakeOpponentAdapters) latest() *uci.FakeAdapter {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.fakes) == 0 {
		return nil
	}
	return a.fakes[len(a.fakes)-1]
}

func newFakeStockfishOpponent(t *testing.T, mode opponentFishMode) (*StockfishOpponentEngine, *fakeOpponentAdapters) {
	t.Helper()
	eng := NewStockfishOpponentEngine("fake-stockfish")
	adapters := &fakeOpponentAdapters{}
	if mode == opponentFishCrashFirstGo {
		adapters.crashGo.Store(true)
	}
	eng.proc.startFn = func(ctx context.Context, path string) (*uci.Client, uci.Adapter, error) {
		n := adapters.starts.Add(1)
		fake := uci.NewFakeAdapter()
		bindOpponentFish(fake, adapters, n)
		client := uci.NewClient(fake)
		if err := client.Handshake(ctx); err != nil {
			_ = fake.Close()
			_ = client.Close()
			return nil, nil, err
		}
		adapters.mu.Lock()
		adapters.fakes = append(adapters.fakes, fake)
		adapters.mu.Unlock()
		return client, fake, nil
	}
	return eng, adapters
}

func bindOpponentFish(fake *uci.FakeAdapter, adapters *fakeOpponentAdapters, startN int32) {
	var multiPV atomic.Int32
	multiPV.Store(1)
	fake.SetHandler(func(cmd string) {
		switch {
		case cmd == "uci":
			fake.Push(
				"id name OpponentFish",
				"option name UCI_Elo type spin default 1320 min 1320 max 3190",
				"option name MultiPV type spin default 1 min 1 max 256",
				"option name Skill Level type spin default 20 min 0 max 20",
				"uciok",
			)
		case cmd == "isready":
			fake.Push("readyok")
		case strings.HasPrefix(cmd, "setoption name MultiPV value "):
			fields := strings.Fields(cmd)
			if len(fields) > 0 {
				if v := fields[len(fields)-1]; v != "" {
					switch v {
					case "1":
						multiPV.Store(1)
					case "2":
						multiPV.Store(2)
					case "3":
						multiPV.Store(3)
					case "4":
						multiPV.Store(4)
					default:
						multiPV.Store(1)
					}
				}
			}
		case strings.HasPrefix(cmd, "go"):
			if adapters.crashGo.Load() && startN == 1 {
				adapters.crashGo.Store(false)
				_ = fake.Close()
				return
			}
			pushOpponentSearch(fake, int(multiPV.Load()))
		case cmd == "stop":
			fake.Push("bestmove e2e4")
		}
	})
}

func pushOpponentSearch(fake *uci.FakeAdapter, multiPV int) {
	lines := []string{
		"info depth 1 multipv 1 score cp 30 nodes 10 pv e2e4 e7e5",
		"info depth 1 multipv 2 score cp 20 nodes 10 pv d2d4 d7d5",
		"info depth 1 multipv 3 score cp 10 nodes 10 pv g1f3 g8f6",
		"info depth 1 multipv 4 score cp 5 nodes 10 pv b1c3 b8c6",
	}
	if multiPV < 1 {
		multiPV = 1
	}
	if multiPV > len(lines) {
		multiPV = len(lines)
	}
	fake.Push(lines[:multiPV]...)
	fake.Push("bestmove e2e4 ponder e7e5")
}

func requireStockfish(t *testing.T) string {
	t.Helper()
	path, err := FindStockfish("")
	if err == nil {
		return path
	}
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Fatalf("Stockfish required in CI: %v", err)
	}
	t.Skipf("Stockfish not found: %v", err)
	return ""
}

func assertLegalOpponentMove(t *testing.T, pos *chess.Position, got OpponentMoveResult) {
	t.Helper()
	if got.Move == nil {
		t.Fatal("PlayMove returned nil move")
	}
	clone, err := clonePosition(pos)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if !clone.IsLegal(*got.Move) {
		t.Fatalf("illegal opponent move %v", *got.Move)
	}
}

func assertHasCmd(t *testing.T, cmds []string, want string) {
	t.Helper()
	for _, cmd := range cmds {
		if cmd == want {
			return
		}
	}
	t.Fatalf("missing command %q in %v", want, cmds)
}

func hasCmdPrefix(cmds []string, prefix string) bool {
	for _, cmd := range cmds {
		if strings.HasPrefix(cmd, prefix) {
			return true
		}
	}
	return false
}

func countSoftPicks(t *testing.T, cands []softPickCandidate, temperature, n int) map[string]int {
	t.Helper()
	rng := rand.New(rand.NewSource(11))
	counts := map[string]int{}
	for i := 0; i < n; i++ {
		got, err := sampleSoftPick(cands, temperature, rng)
		if err != nil {
			t.Fatalf("sampleSoftPick: %v", err)
		}
		counts[got.uci]++
	}
	return counts
}
