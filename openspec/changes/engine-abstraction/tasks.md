# Tasks: Chess Engine Abstraction Layer

## 1. Project Foundation and Engine Interfaces

- [ ] 1.1 Initialize the Go 1.27+ / Laravel Go project with `github.com/corentings/chess/v3` and version-control ignore rules (Go build artifacts, frontend dependencies/builds, local SQLite state, and local env files).
- [ ] 1.2 Implement the engine abstraction layer defining `AnalysisEngine` and `OpponentEngine` Go interfaces, lightweight Stockfish UCI client, cross-platform `FindStockfish()`, score/grading helpers (`PackScore`, `EvalDelta`, `ClassifyMove`, `LineFrames`), deterministic attacker/defender/hanging-piece helpers over `corentings/chess/v3`, preset `Levels`, `StockfishAnalysisEngine` (mutex-serialized `TopMoves`, `EvaluateMove`, `EvaluateBoard`, check-safe `NullMoveThreat`, idempotent `Close`), and `StockfishOpponentEngine` (mutex-serialized `Configure`, `PlayMove` supporting presets and custom Elo/Skill/MultiPV soft-selection configs, idempotent `Close`).

## 2. Reusable Test Doubles and Verification

- [ ] 2.1 Implement reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles and comprehensive `go test -race` unit/integration tests covering `ClassifyMove`, `LineFrames`, attacker/defender helpers, `FindStockfish`, position immutability, check-safe `NullMoveThreat`, concurrent goroutine safety, custom MultiPV opponent selection, clean idempotent shutdown, and real Stockfish integration tests (when a Stockfish binary is present).
- [ ] 2.2 Run `go test -race ./...` and confirm all Phase 1 tests pass before stopping for user review.
