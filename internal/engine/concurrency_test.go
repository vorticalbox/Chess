package engine

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/corentings/chess/v3"
)

const (
	concurrencyGoroutines = 32
	concurrencyIters      = 4
	concurrencyStartFEN   = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	concurrencyAfterE4FEN = "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1"
)

func TestStockfishAnalysisEngineConcurrentRace(t *testing.T) {
	engine := newTestAnalysisEngine(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	errCh := make(chan error, concurrencyGoroutines*concurrencyIters*5)
	for i := 0; i < concurrencyGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fen := concurrencyStartFEN
			if id%2 == 1 {
				fen = concurrencyAfterE4FEN
			}
			for n := 0; n < concurrencyIters; n++ {
				pos, err := parseConcurrencyFEN(fen)
				if err != nil {
					errCh <- err
					return
				}
				before := pos.FEN()
				if err := stressAnalysisEngine(ctx, engine, pos); err != nil {
					errCh <- fmt.Errorf("goroutine %d iter %d: %w", id, n, err)
					return
				}
				if pos.FEN() != before {
					errCh <- fmt.Errorf("goroutine %d mutated its position copy: %s -> %s", id, before, pos.FEN())
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

func TestStockfishOpponentEngineConcurrentRace(t *testing.T) {
	engine, _ := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = engine.Close() })

	cfg, err := PresetConfig("beginner")
	if err != nil {
		t.Fatalf("PresetConfig: %v", err)
	}
	ctx := context.Background()
	if err := engine.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, concurrencyGoroutines*concurrencyIters*2)
	for i := 0; i < concurrencyGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for n := 0; n < concurrencyIters; n++ {
				pos, err := parseConcurrencyFEN(concurrencyStartFEN)
				if err != nil {
					errCh <- err
					return
				}
				before := pos.FEN()
				if err := stressOpponentEngine(ctx, engine, pos, cfg, id%2 == 0); err != nil {
					errCh <- fmt.Errorf("goroutine %d iter %d: %w", id, n, err)
					return
				}
				if pos.FEN() != before {
					errCh <- fmt.Errorf("goroutine %d mutated its position copy: %s -> %s", id, before, pos.FEN())
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

func TestStockfishEnginesConcurrentTogether(t *testing.T) {
	analysis := newTestAnalysisEngine(t)
	opponent, _ := newFakeStockfishOpponent(t, opponentFishOK)
	t.Cleanup(func() { _ = opponent.Close() })

	cfg, err := PresetConfig("casual")
	if err != nil {
		t.Fatalf("PresetConfig: %v", err)
	}
	ctx := context.Background()
	if err := opponent.Configure(ctx, cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, concurrencyGoroutines*concurrencyIters*2)
	for i := 0; i < concurrencyGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for n := 0; n < concurrencyIters; n++ {
				if id%2 == 0 {
					pos, err := parseConcurrencyFEN(concurrencyStartFEN)
					if err != nil {
						errCh <- err
						return
					}
					before := pos.FEN()
					if err := stressAnalysisEngine(ctx, analysis, pos); err != nil {
						errCh <- fmt.Errorf("analysis goroutine %d iter %d: %w", id, n, err)
						return
					}
					if pos.FEN() != before {
						errCh <- fmt.Errorf("analysis goroutine %d mutated its position copy", id)
						return
					}
					continue
				}
				pos, err := parseConcurrencyFEN(concurrencyStartFEN)
				if err != nil {
					errCh <- err
					return
				}
				before := pos.FEN()
				if err := stressOpponentEngine(ctx, opponent, pos, cfg, true); err != nil {
					errCh <- fmt.Errorf("opponent goroutine %d iter %d: %w", id, n, err)
					return
				}
				if pos.FEN() != before {
					errCh <- fmt.Errorf("opponent goroutine %d mutated its position copy", id)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

func stressAnalysisEngine(ctx context.Context, engine *StockfishAnalysisEngine, pos *chess.Position) error {
	if name := engine.Name(); name == "" {
		return fmt.Errorf("Name returned empty string")
	}

	lines, err := engine.TopMoves(ctx, pos, 3, 200)
	if err != nil {
		return fmt.Errorf("TopMoves: %w", err)
	}
	if len(lines) == 0 {
		return fmt.Errorf("TopMoves returned no lines")
	}
	if len(lines[0].PV) == 0 {
		return fmt.Errorf("TopMoves missing PV")
	}

	move, err := chess.UCI().Decode(pos, lines[0].PV[0])
	if err != nil {
		return fmt.Errorf("decode TopMoves PV: %w", err)
	}
	if _, err := engine.EvaluateMove(ctx, pos, &move, 200); err != nil {
		return fmt.Errorf("EvaluateMove: %w", err)
	}

	eval, err := engine.EvaluateBoard(ctx, pos, 200)
	if err != nil {
		return fmt.Errorf("EvaluateBoard: %w", err)
	}
	if eval.Score.CP == nil && eval.Score.Mate == nil {
		return fmt.Errorf("EvaluateBoard missing White-POV score")
	}

	if _, err := engine.NullMoveThreat(ctx, pos, 200); err != nil {
		return fmt.Errorf("NullMoveThreat: %w", err)
	}
	return nil
}

func stressOpponentEngine(ctx context.Context, engine *StockfishOpponentEngine, pos *chess.Position, cfg OpponentConfig, reconfigure bool) error {
	if reconfigure {
		if err := engine.Configure(ctx, cfg); err != nil {
			return fmt.Errorf("Configure: %w", err)
		}
	}

	var playCfg *OpponentConfig
	if !reconfigure {
		copied := cfg
		playCfg = &copied
	}
	got, err := engine.PlayMove(ctx, pos, playCfg)
	if err != nil {
		return fmt.Errorf("PlayMove: %w", err)
	}
	if got.Move == nil {
		return fmt.Errorf("PlayMove returned nil move")
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return err
	}
	if !clone.IsLegal(*got.Move) {
		return fmt.Errorf("PlayMove returned illegal move %v", *got.Move)
	}
	if got.ScoreWhite == nil || (got.ScoreWhite.CP == nil && got.ScoreWhite.Mate == nil) {
		return fmt.Errorf("PlayMove missing ScoreWhite")
	}
	return nil
}

func parseConcurrencyFEN(fen string) (*chess.Position, error) {
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return nil, fmt.Errorf("parse concurrency FEN: %w", err)
	}
	return pos, nil
}
