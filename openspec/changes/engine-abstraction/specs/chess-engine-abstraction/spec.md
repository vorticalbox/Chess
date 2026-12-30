# Spec Delta: chess-engine-abstraction

## Purpose

Decouples all chess analysis and opponent-play callers from raw `python-chess` UCI subprocess management by providing thread-safe `AnalysisEngine` and `OpponentEngine` interfaces with Stockfish implementations and injectable test doubles.

## ADDED Requirements

### Requirement: Thread-safe AnalysisEngine interface
The backend MUST provide an `AnalysisEngine` interface (implemented by `StockfishAnalysisEngine`) exposing thread-safe methods that operate on board copies without mutating caller boards: `top_moves(board, k, nodes)`, `evaluate_move(board, move, nodes)`, `evaluate_board(board, nodes)`, and `null_move_threat(board, nodes)`.

#### Scenario: Top-K MultiPV and single-move evaluation
- **WHEN** a caller invokes `analysis_engine.top_moves(board, k=3, nodes=35000)` or `analysis_engine.evaluate_move(board, move, nodes=35000)`
- **THEN** the engine returns normalized packed line dicts (`score`, `depth`, `nodes`, `bound`, `pv`, `san`) matching existing `pack()` output without mutating `board`

#### Scenario: Null-move threat skipped safely when in check
- **WHEN** a caller invokes `analysis_engine.null_move_threat(board, nodes=25000)` on a board where the side to move is in check
- **THEN** the engine returns `None` without passing an illegal position to Stockfish

#### Scenario: Concurrent analysis requests serialized cleanly
- **WHEN** two threads invoke `analysis_engine` methods simultaneously
- **THEN** internal locking serializes UCI calls so neither call corrupts the engine stream or raises a UCI state error

### Requirement: Thread-safe OpponentEngine interface
The backend MUST provide an `OpponentEngine` interface (implemented by `StockfishOpponentEngine`) exposing `configure(config)` and `play_move(board, config)` under its own internal lock, supporting both named preset levels (`beginner`..`max`) and explicit Elo/skill/depth/MultiPV configurations for future adaptive or alternative engines.

#### Scenario: Playing a move at a named preset level
- **WHEN** a caller configures `opponent_engine` with a preset such as `"club"` and calls `play_move(board)`
- **THEN** the engine returns a legal `chess.Move` and normalized evaluation metadata without touching the analysis engine

#### Scenario: Playing a move with a custom strength configuration
- **WHEN** a caller passes a custom strength config (e.g. low `Skill Level` + `depth` + MultiPV candidate list) to `opponent_engine.play_move()`
- **THEN** the engine applies that configuration safely and returns a legal move for the position

### Requirement: Cross-platform engine discovery and clean lifecycle management
Engine startup MUST resolve the Stockfish binary across Windows, macOS, and Linux (`explicit` path, `STOCKFISH` env var, `engines/` directory, or system `PATH`) with a clear error when missing, and MUST support deterministic `close()` and context-manager teardown without leaking orphan subprocesses.

#### Scenario: Engine closes cleanly on shutdown
- **WHEN** `close()` (or context-manager exit) is called on `StockfishAnalysisEngine` and `StockfishOpponentEngine`
- **THEN** both underlying UCI subprocesses terminate cleanly and repeated `close()` calls are safe no-ops

### Requirement: Dependency injection and zero regression on existing functionality
`ChessCoachSession` MUST accept optional injected `analysis_engine` and `opponent_engine` instances (defaulting to Stockfish implementations when omitted), allowing deterministic unit testing with fake engines while preserving 100% of existing Play, PGN Review, and FEN Analyzer behavior.

#### Scenario: Session operates with injected fake engines in tests
- **WHEN** a test instantiates `ChessCoachSession(analysis_engine=fake_analysis, opponent_engine=fake_opp)` and plays a human move
- **THEN** the move is graded and replied to using the injected fake engines without spawning any Stockfish subprocess
