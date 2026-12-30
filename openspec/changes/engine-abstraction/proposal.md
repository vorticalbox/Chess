# Proposal: Chess Engine Abstraction Layer

## Why

Building an interactive chess teacher from scratch in Go benefits from isolating all Stockfish UCI subprocess management, search/evaluation normalization, move grading, board attacker/defender inspection, and opponent play behind small, concurrency-safe Go interfaces from Phase 1. Establishing the engine abstraction layer first gives every downstream teaching package (Core Play, Plan Mode, Socratic Hints, Plan Chat, Move Tree Forking, and Adaptive Difficulty) a single verified boundary over `github.com/corentings/chess/v3` and Stockfish, enables fast deterministic `go test` suites using fake engines, and keeps alternative opponent engines cleanly pluggable later.

## What Changes

- Initialize the Go 1.27+ / Laravel Go project foundation (dependency manifest declaring `github.com/corentings/chess/v3` and Laravel Go, plus version-control ignore rules excluding build artifacts, frontend dependencies, and local SQLite databases).
- Implement an engine abstraction layer defining clean Go interfaces, shared deterministic chess/grading helpers, and Stockfish UCI implementations for two distinct roles:
  - **`AnalysisEngine` (`StockfishAnalysisEngine`)**: concurrency-safe full-strength analysis operations (`TopMoves`, `EvaluateMove`, `EvaluateBoard`, `NullMoveThreat`, `Name`, `Close`) serialized with an internal `sync.Mutex`, always operating on position copies with `context.Context` cancellation support.
  - **`OpponentEngine` (`StockfishOpponentEngine`)**: concurrency-safe strength-configurable opponent operations (`Configure`, `PlayMove`, `Close`) serialized with its own internal `sync.Mutex`, supporting both named preset `Levels` (`beginner` through `max`) and custom Elo/Skill/depth/MultiPV soft-selection configurations required by `adaptive-skill-coaching`.
- Provide shared deterministic chess and evaluation helpers in the engine layer:
  - `FindStockfish(explicit string)`: cross-platform Stockfish binary discovery (`explicit` path, `STOCKFISH` env var, a local project engines directory across Windows/macOS/Linux, and system `PATH`).
  - `PackScore`, `EvalDelta`, `ClassifyMove`: White-POV / side-to-move score packing, centipawn-loss calculation, and deterministic move grading (`best`, `excellent`, `good`, `inaccuracy`, `mistake`, `blunder`).
  - `LineFrames(pos, uciMoves)`: precomputed FEN/SAN/last-move frame slices for non-destructive board replay in the React frontend.
  - Deterministic board inspection helpers (`Attackers`, `IsHanging`, `LastMoveTargets`, `ValidatePosition`) built on `corentings/chess/v3` for threat extraction, punishing-piece facts, and blind-spot classification.
- Provide lightweight reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles so downstream phases can run fast deterministic `go test` suites without spawning Stockfish subprocesses when not needed, while keeping real Stockfish integration tests intact.

## Capabilities

### New Capabilities

- `chess-engine-abstraction`: Concurrency-safe Go `AnalysisEngine` and `OpponentEngine` interfaces with Stockfish UCI implementations, cross-platform binary discovery, deterministic move grading, attacker/defender and replay-frame helpers, and fake-engine testability.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Project setup**: Go module configuration, Laravel Go scaffold, and version-control ignore rules.
- **Backend**: New Go engine abstraction and chess-helper packages.
- **Downstream specs**: `core-play-app`, `plan-mode-engine`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, and `adaptive-skill-coaching` all consume `AnalysisEngine`, `OpponentEngine`, and the shared deterministic helpers.
- **Tests**: `go test` unit and integration tests covering real Stockfish UCI behavior when available, position immutability, goroutine concurrency safety, null-move check guard, binary discovery, custom MultiPV opponent selection, clean shutdown, move grading, attacker/defender inspection, and fake engines.
- **Out of Scope**: Bundling Stockfish binaries or implementing a Maia engine (kept cleanly pluggable via `OpponentEngine`).
