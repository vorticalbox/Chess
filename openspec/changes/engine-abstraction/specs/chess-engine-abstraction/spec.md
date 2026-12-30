# Spec Delta: chess-engine-abstraction

## Purpose

Provides concurrency-safe Go `AnalysisEngine` and `OpponentEngine` interfaces with Stockfish UCI implementations, deterministic move-grading, attacker/defender, and replay-frame helpers over `github.com/corentings/chess/v3`, cross-platform binary discovery, and injectable test doubles as the engine foundation for all teaching modules.

## ADDED Requirements

### Requirement: Concurrency-safe AnalysisEngine interface
The backend MUST provide an `AnalysisEngine` interface (implemented by `StockfishAnalysisEngine`) exposing context-aware, concurrency-safe methods that never mutate caller positions: `TopMoves(ctx, pos, k, nodes)`, `EvaluateMove(ctx, pos, move, nodes)`, `EvaluateBoard(ctx, pos, nodes)`, and `NullMoveThreat(ctx, pos, nodes)`.

#### Scenario: Top-K MultiPV and single-move evaluation
- **WHEN** a caller invokes `TopMoves(ctx, pos, 3, 35000)` or `EvaluateMove(ctx, pos, move, 35000)`
- **THEN** the engine returns normalized `EngineLine` structs (`Score`, `ScoreWhite`, `Depth`, `Nodes`, `Bound`, `PV`, `SAN`) without mutating `pos`

#### Scenario: Null-move threat skipped safely when in check
- **WHEN** a caller invokes `NullMoveThreat(ctx, pos, 25000)` on a position where the side to move is in check
- **THEN** the engine returns `nil, nil` without passing an illegal position to Stockfish

#### Scenario: Concurrent analysis requests serialized cleanly
- **WHEN** multiple goroutines invoke `AnalysisEngine` methods simultaneously under `go test -race`
- **THEN** internal mutex synchronization serializes UCI calls with zero data races or corrupted UCI output

### Requirement: Concurrency-safe OpponentEngine interface
The backend MUST provide an `OpponentEngine` interface (implemented by `StockfishOpponentEngine`) exposing `Configure(ctx, cfg)` and `PlayMove(ctx, pos, cfg)` under its own internal mutex, supporting both named preset levels and explicit Elo/skill/depth/MultiPV soft-selection configurations for adaptive or alternative engines. Canonical presets MUST be: `beginner` 800, `casual` 1100, `club` 1450, `intermediate` 1650, `advanced` 1900, `master` 2200, and `max` full strength, using Skill/depth below the ~1320 `UCI_Elo` floor and `UCI_LimitStrength`/`UCI_Elo` at or above 1320.

#### Scenario: Playing a move at a named preset level
- **WHEN** a caller configures `OpponentEngine` with a preset such as `"club"` and calls `PlayMove(ctx, pos, nil)`
- **THEN** the engine returns a legal chess move and normalized White-POV score metadata without touching the analysis engine

#### Scenario: Playing a move with a custom MultiPV beginner configuration
- **WHEN** a caller passes a custom strength config (low `Skill Level`, shallow `depth`, and `MultiPV` soft selection) to `PlayMove`
- **THEN** the engine applies that configuration safely, selects a legal candidate move using the configured sampler, and never mutates `pos`

### Requirement: Deterministic move grading, board inspection, and replay-frame helpers
The engine abstraction layer MUST expose deterministic `ClassifyMove`, `LineFrames`, `MaterialSnapshot`, and board attacker/defender/hanging-piece helpers built solely on `corentings/chess/v3` and normalized score structs. Default search budgets MUST be `35000` nodes for analysis/grading/eval and `25000` nodes for `NullMoveThreat` unless a caller overrides `nodes`.

#### Scenario: Move grading thresholds and mate handling
- **WHEN** `ClassifyMove` receives best and played scores across exact matches, small inaccuracies, mistakes, blunders, and mate swings
- **THEN** it returns consistent grade codes (`best`, `excellent`, `good`, `inaccuracy`, `mistake`, `blunder`) and non-negative `LossCP`

#### Scenario: Replay frames and attacker facts built without mutating caller position
- **WHEN** `LineFrames(pos, uciMoves)` or attacker/hanging-piece helpers are called
- **THEN** they return accurate per-ply frames and square attacker/defender facts while leaving `pos` untouched

#### Scenario: Material snapshot from a FEN
- **WHEN** `MaterialSnapshot` is called on a FEN where White has captured a black knight and pawn
- **THEN** it returns those captured pieces and a White material delta of `+4` without requiring the frontend to inspect chess rules

### Requirement: Cross-platform engine discovery, crash/hang recovery, and clean lifecycle management
Engine startup MUST resolve the Stockfish binary across Windows, macOS, and Linux (`explicit` path, `STOCKFISH` env var, a local project engines directory, or system `PATH`) with a clear error when missing, MUST support deterministic idempotent `Close()` teardown without leaking orphan subprocesses, and MUST automatically recover once from an unexpected Stockfish subprocess crash (EOF/broken pipe) or unresponsive hang timeout by killing the wedged child process, logging a `log/slog` warning, respawning Stockfish, re-applying the last `OpponentConfig` (for `StockfishOpponentEngine`), and retrying the in-flight call once. After explicit `Close()`, engines MUST NOT respawn and MUST return `ErrEngineClosed`.

#### Scenario: Engine closes cleanly on shutdown
- **WHEN** `Close()` is called on `StockfishAnalysisEngine` and `StockfishOpponentEngine`
- **THEN** both underlying UCI subprocesses terminate cleanly, repeated `Close()` calls are safe no-ops, and subsequent calls return `ErrEngineClosed` without respawning

#### Scenario: Subprocess crash mid-session recovers automatically without wedging play
- **WHEN** the underlying Stockfish child process exits unexpectedly or hangs past its call deadline during `TopMoves` or `PlayMove`
- **THEN** the engine kills any wedged process, logs a `log/slog` warning, respawns a fresh Stockfish subprocess (re-applying the configured `OpponentConfig` for `StockfishOpponentEngine`), and completes the call cleanly on the single automatic retry

### Requirement: Injectable fake engines for deterministic testing
Reusable `FakeAnalysisEngine` and `FakeOpponentEngine` implementations MUST satisfy `AnalysisEngine` and `OpponentEngine`, validate move legality with `corentings/chess/v3`, and allow downstream packages to run full `go test -race` suites without spawning Stockfish subprocesses.

#### Scenario: Fake engines validate legality and return deterministic results
- **WHEN** a downstream test injects `FakeAnalysisEngine` and `FakeOpponentEngine`
- **THEN** legal moves produce deterministic evaluations/replies and illegal moves return clear errors without spawning any subprocess
