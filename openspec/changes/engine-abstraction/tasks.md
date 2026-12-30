# Tasks: Chess Engine Abstraction Layer

## 1. Engine Protocols and Stockfish Implementations

- [ ] 1.1 Create `src/engine.py` defining `AnalysisEngine` and `OpponentEngine` protocols, cross-platform `find_stockfish()` discovery, `StockfishAnalysisEngine` (wrapping `search` and `pack` with internal `RLock`, preserving `"iteration"` metadata, implementing `top_moves`, `evaluate_move`, `evaluate_board`, `null_move_threat`, and idempotent `close()`), and `StockfishOpponentEngine` (internal lock, `configure`, `play_move` supporting both preset `LEVELS` and custom configs, and idempotent `close()`). Verify with unit tests in `src/test_engine.py` covering board immutability, check-safe `null_move_threat`, thread-safety, and clean shutdown.

## 2. Session Refactor and Fake Engine Testability

- [ ] 2.1 Refactor `ChessCoachSession` and `build_coaching_record` in `src/web_app.py` to accept injectable `analysis_engine` and `opponent_engine` instances (defaulting to Stockfish implementations) and route Play grading, opponent replies, hints, and coaching searches through those interfaces while keeping `PgnReviewManager` and `analyze_fen_position` working cleanly. Verify with fake-engine unit tests in `src/test_engine.py` and existing Stockfish tests in `src/test_web_app.py`.

## 3. Documentation and Verification

- [ ] 3.1 Update `ARCHITECTURE.md` (module map / engine boundary note) to document `src/engine.py`'s `AnalysisEngine` and `OpponentEngine` abstractions.
- [ ] 3.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`) and confirm zero regressions before stopping for user review.
