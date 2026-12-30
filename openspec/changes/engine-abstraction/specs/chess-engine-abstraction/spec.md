# Spec Delta: chess-engine-abstraction

## Purpose

Provides thread-safe `AnalysisEngine` and `OpponentEngine` interfaces with Stockfish UCI implementations, deterministic move-grading and replay-frame helpers, cross-platform binary discovery, and injectable test doubles as the engine foundation for all teaching modules.

## ADDED Requirements

### Requirement: Thread-safe AnalysisEngine interface
The backend MUST provide an `AnalysisEngine` interface (implemented by `StockfishAnalysisEngine`) exposing thread-safe methods that operate on board copies without mutating caller boards: `top_moves(board, k, nodes)`, `evaluate_move(board, move, nodes)`, `evaluate_board(board, nodes)`, and `null_move_threat(board, nodes)`.

#### Scenario: Top-K MultiPV and single-move evaluation
- **WHEN** a caller invokes `analysis_engine.top_moves(board, k=3, nodes=35000)` or `analysis_engine.evaluate_move(board, move, nodes=35000)`
- **THEN** the engine returns normalized packed line dicts (`score`, `score_white`, `depth`, `nodes`, `bound`, `pv`, `san`) without mutating `board`

#### Scenario: Null-move threat skipped safely when in check
- **WHEN** a caller invokes `analysis_engine.null_move_threat(board, nodes=25000)` on a board where the side to move is in check
- **THEN** the engine returns `None` without passing an illegal position to Stockfish

#### Scenario: Concurrent analysis requests serialized cleanly
- **WHEN** two threads invoke `analysis_engine` methods simultaneously
- **THEN** internal locking serializes UCI calls so neither call corrupts the engine stream or raises a UCI state error

### Requirement: Thread-safe OpponentEngine interface
The backend MUST provide an `OpponentEngine` interface (implemented by `StockfishOpponentEngine`) exposing `configure(config)` and `play_move(board, config)` under its own internal lock, supporting both named preset levels (`beginner`..`max`) and explicit Elo/skill/depth/MultiPV soft-selection configurations for adaptive or alternative engines.

#### Scenario: Playing a move at a named preset level
- **WHEN** a caller configures `opponent_engine` with a preset such as `"club"` and calls `play_move(board)`
- **THEN** the engine returns a legal `chess.Move` and normalized White-POV score metadata without touching the analysis engine

#### Scenario: Playing a move with a custom MultiPV beginner configuration
- **WHEN** a caller passes a custom strength config (e.g. low `Skill Level`, shallow `depth`, and `multipv` soft selection) to `opponent_engine.play_move()`
- **THEN** the engine applies that configuration safely, selects a legal candidate move using the configured sampler, and never mutates `board`

### Requirement: Deterministic move grading and replay-frame helpers
The engine abstraction layer MUST expose deterministic `classify_move(best_score, played_score, same_move)` and `line_frames(board, uci_moves)` helpers built solely on `python-chess` and normalized score dicts.

#### Scenario: Move grading thresholds and mate handling
- **WHEN** `classify_move()` receives best and played scores across exact matches, small inaccuracies, mistakes, blunders, and mate swings
- **THEN** it returns consistent grade codes (`best`, `excellent`, `good`, `inaccuracy`, `mistake`, `blunder`) and non-negative `loss_cp`

#### Scenario: Replay frames built without mutating caller board
- **WHEN** `line_frames(board, uci_moves)` is called with a valid legal UCI sequence
- **THEN** it returns per-ply `{uci, san, from, to, fen, check_square}` frames while leaving `board` untouched

### Requirement: Cross-platform engine discovery and clean lifecycle management
Engine startup MUST resolve the Stockfish binary across Windows, macOS, and Linux (`explicit` path, `STOCKFISH` env var, a local project engines directory, or system `PATH`) with a clear error when missing, and MUST support deterministic `close()` and context-manager teardown without leaking orphan subprocesses.

#### Scenario: Engine closes cleanly on shutdown
- **WHEN** `close()` (or context-manager exit) is called on `StockfishAnalysisEngine` and `StockfishOpponentEngine`
- **THEN** both underlying UCI subprocesses terminate cleanly and repeated `close()` calls are safe no-ops

### Requirement: Injectable fake engines for deterministic testing
Reusable `FakeAnalysisEngine` and `FakeOpponentEngine` implementations MUST satisfy `AnalysisEngine` and `OpponentEngine`, validate move legality with `python-chess`, and allow downstream modules to run full unit tests without spawning Stockfish subprocesses.

#### Scenario: Fake engines validate legality and return deterministic results
- **WHEN** a downstream test injects `FakeAnalysisEngine` and `FakeOpponentEngine`
- **THEN** legal moves produce deterministic evaluations/replies and illegal moves raise clear errors without spawning any subprocess
