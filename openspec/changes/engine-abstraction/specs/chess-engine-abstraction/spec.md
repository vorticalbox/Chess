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
The backend MUST provide an `OpponentEngine` interface (implemented by `StockfishOpponentEngine`) exposing `Configure(ctx, cfg)` and `PlayMove(ctx, pos, cfg)` under its own internal mutex, supporting both named preset levels (`beginner`..`max`) and explicit Elo/skill/depth/MultiPV soft-selection configurations for adaptive or alternative engines.

#### Scenario: Playing a move at a named preset level
- **WHEN** a caller configures `OpponentEngine` with a preset such as `"club"` and calls `PlayMove(ctx, pos, nil)`
- **THEN** the engine returns a legal chess move and normalized White-POV score metadata without touching the analysis engine

#### Scenario: Playing a move with a custom MultiPV beginner configuration
- **WHEN** a caller passes a custom strength config (low `Skill Level`, shallow `depth`, and `MultiPV` soft selection) to `PlayMove`
- **THEN** the engine applies that configuration safely, selects a legal candidate move using the configured sampler, and never mutates `pos`

### Requirement: Deterministic move grading, board inspection, and replay-frame helpers
The engine abstraction layer MUST expose deterministic `ClassifyMove`, `LineFrames`, and board attacker/defender/hanging-piece helpers built solely on `corentings/chess/v3` and normalized score structs.

#### Scenario: Move grading thresholds and mate handling
- **WHEN** `ClassifyMove` receives best and played scores across exact matches, small inaccuracies, mistakes, blunders, and mate swings
- **THEN** it returns consistent grade codes (`best`, `excellent`, `good`, `inaccuracy`, `mistake`, `blunder`) and non-negative `LossCP`

#### Scenario: Replay frames and attacker facts built without mutating caller position
- **WHEN** `LineFrames(pos, uciMoves)` or attacker/hanging-piece helpers are called
- **THEN** they return accurate per-ply frames and square attacker/defender facts while leaving `pos` untouched

### Requirement: Cross-platform engine discovery and clean lifecycle management
Engine startup MUST resolve the Stockfish binary across Windows, macOS, and Linux (`explicit` path, `STOCKFISH` env var, a local project engines directory, or system `PATH`) with a clear error when missing, and MUST support deterministic idempotent `Close()` teardown without leaking orphan subprocesses.

#### Scenario: Engine closes cleanly on shutdown
- **WHEN** `Close()` is called on `StockfishAnalysisEngine` and `StockfishOpponentEngine`
- **THEN** both underlying UCI subprocesses terminate cleanly and repeated `Close()` calls are safe no-ops

### Requirement: Injectable fake engines for deterministic testing
Reusable `FakeAnalysisEngine` and `FakeOpponentEngine` implementations MUST satisfy `AnalysisEngine` and `OpponentEngine`, validate move legality with `corentings/chess/v3`, and allow downstream packages to run full `go test -race` suites without spawning Stockfish subprocesses.

#### Scenario: Fake engines validate legality and return deterministic results
- **WHEN** a downstream test injects `FakeAnalysisEngine` and `FakeOpponentEngine`
- **THEN** legal moves produce deterministic evaluations/replies and illegal moves return clear errors without spawning any subprocess
