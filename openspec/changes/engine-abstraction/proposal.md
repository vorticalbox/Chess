# Proposal: Chess Engine Abstraction Layer

## Why

Building an interactive chess teacher from scratch benefits from isolating all Stockfish UCI process management, search/evaluation normalization, move grading, and opponent play behind small, thread-safe interfaces from Phase 1. Establishing `src/engine.py` first gives every downstream teaching module (Core Play, Plan Mode, Socratic Hints, Plan Chat, Move Tree Forking, and Adaptive Difficulty) a single verified boundary over `python-chess` and Stockfish, enables fast deterministic unit tests using fake engines, and keeps alternative opponent engines cleanly pluggable later.

## What Changes

- Initialize project basics: `requirements.txt` (declaring `python-chess`) and `.gitignore` (ignoring Python caches, virtualenvs, and local SQLite state files under `state/`).
- Create `src/engine.py` defining clean protocol interfaces, shared evaluation/grading helpers, and Stockfish UCI implementations for two distinct roles:
  - **`AnalysisEngine` (`StockfishAnalysisEngine`)**: thread-safe full-strength analysis operations (`top_moves`, `evaluate_move`, `evaluate_board`, `null_move_threat`, `name`, `close`) behind an internal `RLock`, always operating on board copies.
  - **`OpponentEngine` (`StockfishOpponentEngine`)**: thread-safe strength-configurable opponent operations (`configure`, `play_move`, `close`) behind an internal `Lock`, supporting both named preset `LEVELS` (`beginner` through `max`) and custom Elo/Skill/depth/MultiPV soft-selection configurations required by `adaptive-skill-coaching`.
- Provide shared deterministic chess-evaluation helpers in `src/engine.py`:
  - `find_stockfish(explicit=None)`: cross-platform Stockfish binary discovery (`explicit` path, `STOCKFISH` env var, `engines/` directory across Windows/macOS/Linux, and `PATH`).
  - `pack_score`, `eval_delta`, `classify_move`: White-POV / side-to-move score packing, centipawn-loss calculation, and deterministic move grading (`best`, `excellent`, `good`, `inaccuracy`, `mistake`, `blunder`).
  - `line_frames(board, uci_moves)`: precomputed FEN/SAN/last-move frame lists for non-destructive board replay in the frontend.
- Provide lightweight reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles so downstream phases can be unit-tested deterministically without spawning Stockfish processes when not needed, while keeping real Stockfish integration tests intact.

## Capabilities

### New Capabilities

- `chess-engine-abstraction`: Thread-safe `AnalysisEngine` and `OpponentEngine` protocols with Stockfish UCI implementations, cross-platform binary discovery, deterministic move grading and replay-frame helpers, and fake-engine testability.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Project setup**: New `requirements.txt`, `.gitignore`.
- **Backend**: New `src/engine.py`.
- **Downstream specs**: `core-play-app`, `plan-mode-engine`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, and `adaptive-skill-coaching` all consume `AnalysisEngine`, `OpponentEngine`, and the shared grading/frame helpers from `src/engine.py`.
- **Tests**: New `src/test_engine.py` (covering real Stockfish wrapper behavior when available, board immutability, thread-safety, null-move check guard, binary discovery, custom MultiPV opponent selection, clean shutdown, move grading, and fake engines).
- **Out of Scope**: Bundling Stockfish binaries or implementing a Maia engine (kept cleanly pluggable via `OpponentEngine`).
