# Tasks: Chess Engine Abstraction Layer

## 1. Engine Interfaces, UCI Client, and Recovery

- [ ] 1.1 Implement the engine abstraction layer (on top of the Phase 0 Go 1.27+ / Laravel Go scaffold) defining `AnalysisEngine` and `OpponentEngine` Go interfaces, lightweight Stockfish UCI client with per-call timeout guards and automatic single-retry subprocess crash/hang recovery (respawning cleanly, logging via `log/slog`, re-applying last `OpponentConfig`, and never respawning after `Close()`), cross-platform `FindStockfish()`, score/grading helpers (`PackScore`, `EvalDelta`, `ClassifyMove`, `LineFrames`), deterministic attacker/defender/hanging-piece helpers over `corentings/chess/v3`, preset `Levels`, `StockfishAnalysisEngine` (mutex-serialized `TopMoves`, `EvaluateMove`, `EvaluateBoard`, check-safe `NullMoveThreat`, idempotent `Close`), and `StockfishOpponentEngine` (mutex-serialized `Configure`, `PlayMove` supporting presets and custom Elo/Skill/MultiPV soft-selection configs, idempotent `Close`).

## 2. Reusable Test Doubles and Verification

- [ ] 2.1 Implement reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles and comprehensive `go test -race` unit/integration tests covering `ClassifyMove`, `LineFrames`, attacker/defender helpers, `FindStockfish`, position immutability, check-safe `NullMoveThreat`, concurrent goroutine safety, custom MultiPV opponent selection, simulated subprocess crash/EOF & hang-timeout recovery (including `OpponentConfig` re-application and no respawn after `Close()`), clean idempotent shutdown, and real Stockfish integration tests (when a Stockfish binary is present).
- [ ] 2.2 Run `go vet ./...` and `go test -race ./...` and confirm all Phase 1 tests pass before stopping for user review.
