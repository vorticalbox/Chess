# Tasks: Chess Engine Abstraction Layer

## 1. Project Foundation and Engine Protocols

- [ ] 1.1 Set up project dependency configuration (`python-chess`) and version-control ignore rules (Python caches, virtual environments, local SQLite database artifacts, and local env configuration).
- [ ] 1.2 Implement the engine abstraction layer defining `AnalysisEngine` and `OpponentEngine` protocols, cross-platform `find_stockfish()`, score helpers (`pack_score`, `eval_delta`, `classify_move`, `line_frames`), preset `LEVELS`, `StockfishAnalysisEngine` (internal `RLock`, `top_moves`, `evaluate_move`, `evaluate_board`, check-safe `null_move_threat`, idempotent `close()`), and `StockfishOpponentEngine` (internal `Lock`, `configure`, `play_move` supporting both preset `LEVELS` and custom Elo/Skill/MultiPV soft-selection configs, idempotent `close()`).

## 2. Reusable Test Doubles and Verification

- [ ] 2.1 Implement reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles and comprehensive unit/integration tests covering `classify_move`, `line_frames`, `find_stockfish`, board immutability, check-safe `null_move_threat`, concurrent thread-safety, custom MultiPV opponent selection, clean idempotent shutdown, and real Stockfish integration tests (when a Stockfish binary is present).
- [ ] 2.2 Run the Python test suite and confirm all Phase 1 tests pass before stopping for user review.
