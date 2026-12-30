# Proposal: Chess Engine Abstraction Layer

## Why

Stockfish UCI plumbing is currently spread across `src/test_stockfish.py` (`engine_path`, `pack`, `delta`), `src/iterations.py` (`search`), `src/web_app.py` (raw `SimpleEngine.popen_uci`, `coach_engine`, `opp_engine`, `engine_lock`, `opp_lock`, `LEVELS`), and `src/studio_analysis.py`. Introducing a small, thread-safe engine abstraction before building Plan Mode, Socratic Hints, Move Tree Forking, and Adaptive Difficulty decouples all teaching modules from raw `python-chess` UCI internals, enables fast unit tests with fake engines, and makes swapping or adding opponent engines straightforward later.

## What Changes

- Create `src/engine.py` defining clean protocol/base interfaces and Stockfish implementations for two distinct roles:
  - **`AnalysisEngine` (`StockfishAnalysisEngine`)**: thread-safe full-strength analysis operations (`top_moves`, `evaluate_move`, `evaluate_board`, `null_move_threat`, `name`, `close`) wrapping existing `search` (`src/iterations.py`) and `pack` / `delta` (`src/test_stockfish.py`) behind an internal lock.
  - **`OpponentEngine` (`StockfishOpponentEngine`)**: thread-safe strength-configurable opponent operations (`configure`, `play_move`, `close`) supporting both static `LEVELS` and custom Elo/MultiPV configs needed by `adaptive-skill-coaching`.
- Centralize cross-platform Stockfish binary discovery (`STOCKFISH` env var, `engines/` directory across Windows/macOS/Linux, and `PATH`) and clean process teardown inside `src/engine.py`.
- Refactor `ChessCoachSession` in `src/web_app.py` to accept injectable `analysis_engine` and `opponent_engine` instances (defaulting to the Stockfish implementations), removing direct raw `SimpleEngine` / lock boilerplate from Play routes while keeping existing `studio_analysis.py` callers compatible.
- Provide a lightweight reusable `FakeAnalysisEngine` / `FakeOpponentEngine` test helper in tests so downstream features can be unit-tested deterministically without spawning Stockfish processes when not needed, while keeping real Stockfish integration tests intact.

## Capabilities

### New Capabilities

- `chess-engine-abstraction`: Thread-safe `AnalysisEngine` and `OpponentEngine` protocols with Stockfish UCI implementations, cross-platform binary discovery, dependency injection into `ChessCoachSession`, and fake-engine testability.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/engine.py`, refactored engine wiring in `src/web_app.py` (and thin compatibility adapter for `src/studio_analysis.py` if needed).
- **Downstream specs**: `plan-mode-engine`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, and `adaptive-skill-coaching` consume `AnalysisEngine` and `OpponentEngine` rather than raw `chess.engine.SimpleEngine`.
- **Tests**: New `src/test_engine.py` (covering real Stockfish wrapper behavior, thread-safety, null-move check guard, binary discovery, clean shutdown, and fake-engine injection into `ChessCoachSession`), plus verifying all 55 existing tests pass unchanged.
- **Out of Scope**: Rewriting `src/iterations.py`'s search algorithm, bundling Stockfish binaries, or implementing a Maia engine (now cleanly pluggable later via `OpponentEngine`).
