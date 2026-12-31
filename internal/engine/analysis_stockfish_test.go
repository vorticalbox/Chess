package engine

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine/uci"
)

func TestStockfishAnalysisEngineImplementsInterface(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	var _ AnalysisEngine = engine
	if engine.Name() == "" {
		t.Fatal("Name returned empty string")
	}
}

func TestStockfishAnalysisEngineDoesNotMutateCallerPosition(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	ctx := context.Background()

	start := chess.StartingPosition()
	assertUnchanged(t, start, func() {
		lines, err := engine.TopMoves(ctx, start, 3, 1000)
		if err != nil {
			t.Fatalf("TopMoves: %v", err)
		}
		if len(lines) != 3 {
			t.Fatalf("TopMoves len = %d, want 3", len(lines))
		}
		assertCompleteEngineLine(t, start, lines[0])
	})

	afterE4 := start.Update(mustLegalMove(t, start, "e2e4"))
	assertUnchanged(t, afterE4, func() {
		move := mustLegalMove(t, afterE4, "e7e5")
		line, err := engine.EvaluateMove(ctx, afterE4, &move, 1000)
		if err != nil {
			t.Fatalf("EvaluateMove: %v", err)
		}
		assertCompleteEngineLine(t, afterE4, line)
		if line.ScoreWhite.CP == nil && line.ScoreWhite.Mate == nil {
			t.Fatal("EvaluateMove missing ScoreWhite")
		}
		if afterE4.Turn() == chess.Black && line.Score.CP != nil && line.ScoreWhite.CP != nil {
			if *line.ScoreWhite.CP != -*line.Score.CP {
				t.Fatalf("black-to-move ScoreWhite = %d, want %d", *line.ScoreWhite.CP, -*line.Score.CP)
			}
		}
	})

	assertUnchanged(t, start, func() {
		eval, err := engine.EvaluateBoard(ctx, start, 1000)
		if err != nil {
			t.Fatalf("EvaluateBoard: %v", err)
		}
		if eval.Terminal {
			t.Fatal("starting position reported terminal")
		}
		if eval.Score.CP == nil && eval.Score.Mate == nil {
			t.Fatal("EvaluateBoard missing White-POV score")
		}
	})

	assertUnchanged(t, start, func() {
		threat, err := engine.NullMoveThreat(ctx, start, 1000)
		if err != nil {
			t.Fatalf("NullMoveThreat: %v", err)
		}
		if threat == nil {
			t.Fatal("NullMoveThreat start returned nil")
		}
		flipped := start.Update(chess.NewNullMove())
		assertCompleteEngineLine(t, flipped, *threat)
	})
}

func TestStockfishAnalysisEngineNullMoveThreatGuards(t *testing.T) {
	recorder := &analysisFishRecorder{}
	engine := newTestAnalysisEngineWithRecorder(t, recorder)
	ctx := context.Background()

	inCheck := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	if !inCheck.IsCheck() {
		t.Fatal("fixture must be in check")
	}
	assertUnchanged(t, inCheck, func() {
		line, err := engine.NullMoveThreat(ctx, inCheck, 25000)
		if err != nil {
			t.Fatalf("NullMoveThreat in check: %v", err)
		}
		if line != nil {
			t.Fatalf("in-check NullMoveThreat = %+v, want nil", line)
		}
	})

	invalidFlip := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 w - - 0 1")
	if invalidFlip.IsCheck() {
		t.Fatal("invalid-flip fixture side to move must not be in check")
	}
	assertUnchanged(t, invalidFlip, func() {
		line, err := engine.NullMoveThreat(ctx, invalidFlip, 25000)
		if err != nil {
			t.Fatalf("NullMoveThreat invalid flip: %v", err)
		}
		if line != nil {
			t.Fatalf("invalid flipped NullMoveThreat = %+v, want nil", line)
		}
	})

	for _, cmd := range recorder.commands() {
		if strings.HasPrefix(cmd, "go") || strings.HasPrefix(cmd, "position ") {
			t.Fatalf("guarded NullMoveThreat sent %q to Stockfish: %v", cmd, recorder.commands())
		}
	}

	start := chess.StartingPosition()
	threat, err := engine.NullMoveThreat(ctx, start, 25000)
	if err != nil {
		t.Fatalf("NullMoveThreat start: %v", err)
	}
	if threat == nil {
		t.Fatal("legal NullMoveThreat returned nil")
	}
}

func TestStockfishAnalysisEngineRejectsIllegalMove(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	pos := chess.StartingPosition()
	before := pos.FEN()
	illegal := chess.NewMove(chess.E2, chess.E5)
	_, err := engine.EvaluateMove(context.Background(), pos, &illegal, 1000)
	if err == nil {
		t.Fatal("EvaluateMove accepted illegal e2e5")
	}
	if pos.FEN() != before {
		t.Fatal("illegal EvaluateMove mutated caller position")
	}
}

func TestStockfishAnalysisEngineCloseBlocksRespawn(t *testing.T) {
	recorder := &analysisFishRecorder{}
	engine := newTestAnalysisEngineWithRecorder(t, recorder)
	ctx := context.Background()
	pos := chess.StartingPosition()

	if err := engine.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := engine.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := engine.TopMoves(ctx, pos, 1, 1000); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("TopMoves after Close = %v, want ErrEngineClosed", err)
	}
	if _, err := engine.EvaluateBoard(ctx, pos, 1000); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("EvaluateBoard after Close = %v, want ErrEngineClosed", err)
	}
	if _, err := engine.NullMoveThreat(ctx, pos, 1000); !errors.Is(err, ErrEngineClosed) {
		t.Fatalf("NullMoveThreat after Close = %v, want ErrEngineClosed", err)
	}
	if recorder.starts() != 1 {
		t.Fatalf("starts = %d, want 1 (no respawn after Close)", recorder.starts())
	}
}

func TestStockfishAnalysisEngineConcurrentCalls(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	pos := chess.StartingPosition()
	before := pos.FEN()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := engine.TopMoves(context.Background(), pos, 2, 200); err != nil {
				t.Errorf("TopMoves: %v", err)
			}
			if _, err := engine.EvaluateBoard(context.Background(), pos, 200); err != nil {
				t.Errorf("EvaluateBoard: %v", err)
			}
		}()
	}
	wg.Wait()
	if pos.FEN() != before {
		t.Fatal("concurrent analysis mutated caller position")
	}
}

func TestStockfishAnalysisEngineIntegration(t *testing.T) {
	engine := openIntegrationAnalysisEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pos := chess.StartingPosition()
	before := pos.FEN()
	lines, err := engine.TopMoves(ctx, pos, 3, 8000)
	if err != nil {
		t.Fatalf("TopMoves: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("integration TopMoves mutated caller position")
	}
	if len(lines) == 0 {
		t.Fatal("TopMoves returned no lines")
	}
	if len(lines) > 3 {
		t.Fatalf("TopMoves len = %d, want <= 3", len(lines))
	}
	for i, line := range lines {
		assertCompleteEngineLine(t, pos, line)
		if line.Depth <= 0 {
			t.Fatalf("line %d depth = %d", i, line.Depth)
		}
	}

	move := mustLegalMove(t, pos, lines[0].PV[0])
	played, err := engine.EvaluateMove(ctx, pos, &move, 8000)
	if err != nil {
		t.Fatalf("EvaluateMove: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("integration EvaluateMove mutated caller position")
	}
	assertCompleteEngineLine(t, pos, played)

	eval, err := engine.EvaluateBoard(ctx, pos, 8000)
	if err != nil {
		t.Fatalf("EvaluateBoard: %v", err)
	}
	if eval.Terminal {
		t.Fatal("starting EvaluateBoard reported terminal")
	}
	if eval.Score.CP == nil && eval.Score.Mate == nil {
		t.Fatal("EvaluateBoard missing White-POV score")
	}

	threat, err := engine.NullMoveThreat(ctx, pos, 5000)
	if err != nil {
		t.Fatalf("NullMoveThreat: %v", err)
	}
	if threat == nil {
		t.Fatal("starting NullMoveThreat returned nil")
	}
	flipped := pos.Update(chess.NewNullMove())
	assertCompleteEngineLine(t, flipped, *threat)

	inCheck := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	skipped, err := engine.NullMoveThreat(ctx, inCheck, 5000)
	if err != nil {
		t.Fatalf("in-check NullMoveThreat: %v", err)
	}
	if skipped != nil {
		t.Fatal("in-check NullMoveThreat should return nil, nil")
	}
}

func newTestAnalysisEngine(t *testing.T) *StockfishAnalysisEngine {
	t.Helper()
	return newTestAnalysisEngineWithRecorder(t, &analysisFishRecorder{})
}

func newTestAnalysisEngineWithRecorder(t *testing.T, recorder *analysisFishRecorder) *StockfishAnalysisEngine {
	t.Helper()
	proc := newEngineProcess("fake-stockfish", analysisEngineRole)
	proc.startFn = recorder.startFn
	engine, err := startStockfishAnalysisEngine(proc)
	if err != nil {
		t.Fatalf("start fake analysis engine: %v", err)
	}
	t.Cleanup(func() { _ = engine.Close() })
	return engine
}

func openIntegrationAnalysisEngine(t *testing.T) *StockfishAnalysisEngine {
	t.Helper()
	requireStockfish(t)
	engine, err := NewStockfishAnalysisEngine("")
	if err != nil {
		t.Fatalf("NewStockfishAnalysisEngine: %v", err)
	}
	t.Cleanup(func() { _ = engine.Close() })
	return engine
}

func requireStockfish(t *testing.T) string {
	t.Helper()
	path, err := FindStockfish("")
	if err != nil {
		if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
			t.Fatalf("Stockfish is required in CI: %v", err)
		}
		t.Skipf("stockfish unavailable: %v", err)
	}
	return path
}

func assertUnchanged(t *testing.T, pos *chess.Position, fn func()) {
	t.Helper()
	before := pos.FEN()
	fn()
	if pos.FEN() != before {
		t.Fatalf("caller position mutated: %s -> %s", before, pos.FEN())
	}
}

func assertCompleteEngineLine(t *testing.T, pos *chess.Position, line EngineLine) {
	t.Helper()
	if line.Score.CP == nil && line.Score.Mate == nil {
		t.Fatal("EngineLine missing Score")
	}
	if line.ScoreWhite.CP == nil && line.ScoreWhite.Mate == nil {
		t.Fatal("EngineLine missing ScoreWhite")
	}
	if line.Bound == "" {
		t.Fatal("EngineLine missing Bound")
	}
	if len(line.PV) == 0 {
		t.Fatal("EngineLine missing PV")
	}
	if len(line.SAN) != len(line.PV) {
		t.Fatalf("SAN %v does not match PV %v", line.SAN, line.PV)
	}
	assertLegalPV(t, pos, line)
}

type analysisFishRecorder struct {
	mu       sync.Mutex
	adapters []*uci.FakeAdapter
	nStarts  int
}

func (r *analysisFishRecorder) startFn(ctx context.Context, path string) (*uci.Client, uci.Adapter, error) {
	fake := uci.NewFakeAdapter()
	bindAnalysisFish(fake)
	client := uci.NewClient(fake)
	if err := client.Handshake(ctx); err != nil {
		_ = fake.Close()
		_ = client.Close()
		return nil, nil, err
	}
	r.mu.Lock()
	r.nStarts++
	r.adapters = append(r.adapters, fake)
	r.mu.Unlock()
	return client, fake, nil
}

func (r *analysisFishRecorder) starts() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.nStarts
}

func (r *analysisFishRecorder) commands() []string {
	r.mu.Lock()
	adapters := append([]*uci.FakeAdapter{}, r.adapters...)
	r.mu.Unlock()
	var out []string
	for _, fake := range adapters {
		out = append(out, fake.Commands()...)
	}
	return out
}

func bindAnalysisFish(fake *uci.FakeAdapter) {
	var (
		mu      sync.Mutex
		fen     = chess.StartingPosition().FEN()
		multiPV = 1
	)
	fake.SetHandler(func(cmd string) {
		switch {
		case cmd == "uci":
			fake.Push(
				"id name AnalysisFish",
				"option name MultiPV type spin default 1 min 1 max 256",
				"uciok",
			)
		case cmd == "isready":
			fake.Push("readyok")
		case strings.HasPrefix(cmd, "setoption name MultiPV value "):
			value := strings.TrimPrefix(cmd, "setoption name MultiPV value ")
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil && n > 0 {
				mu.Lock()
				multiPV = n
				mu.Unlock()
			}
		case strings.HasPrefix(cmd, "position fen "):
			mu.Lock()
			fen = strings.TrimPrefix(cmd, "position fen ")
			mu.Unlock()
		case strings.HasPrefix(cmd, "go"):
			mu.Lock()
			curFEN, k := fen, multiPV
			mu.Unlock()
			pushAnalysisSearch(fake, curFEN, k, cmd)
		case cmd == "stop":
			fake.Push("bestmove (none)")
		}
	})
}

func pushAnalysisSearch(fake *uci.FakeAdapter, fen string, multiPV int, goCmd string) {
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		fake.Push("bestmove (none)")
		return
	}
	legal := pos.LegalMoves()
	if search := searchMovesFromGo(goCmd); len(search) > 0 {
		filtered := legal[:0]
		for _, move := range legal {
			uciMove, encErr := chess.UCI().Encode(pos, move)
			if encErr != nil {
				continue
			}
			for _, want := range search {
				if uciMove == want {
					filtered = append(filtered, move)
					break
				}
			}
		}
		legal = filtered
	}
	if len(legal) == 0 {
		fake.Push("bestmove (none)")
		return
	}
	if multiPV <= 0 {
		multiPV = 1
	}
	if multiPV > len(legal) {
		multiPV = len(legal)
	}

	nodes := nodesFromGo(goCmd)
	if nodes <= 0 {
		nodes = 1
	}
	best := ""
	for i := 0; i < multiPV; i++ {
		uciMove, err := chess.UCI().Encode(pos, legal[i])
		if err != nil {
			continue
		}
		if best == "" {
			best = uciMove
		}
		fake.Push(
			"info depth 4 multipv " + strconv.Itoa(i+1) +
				" score cp " + strconv.Itoa(30-i*5) +
				" nodes " + strconv.Itoa(nodes) +
				" pv " + uciMove,
		)
	}
	if best == "" {
		fake.Push("bestmove (none)")
		return
	}
	fake.Push("bestmove " + best)
}

func searchMovesFromGo(cmd string) []string {
	fields := strings.Fields(cmd)
	for i, field := range fields {
		if field == "searchmoves" && i+1 < len(fields) {
			return append([]string{}, fields[i+1:]...)
		}
	}
	return nil
}

func nodesFromGo(cmd string) int {
	fields := strings.Fields(cmd)
	for i, field := range fields {
		if field == "nodes" && i+1 < len(fields) {
			n, err := strconv.Atoi(fields[i+1])
			if err == nil {
				return n
			}
		}
	}
	return 0
}
