# Tasks: Chess Engine Abstraction Layer

## 1. Project Foundation and Engine Protocols

- [ ] 1.1 Create `requirements.txt` (declaring `python-chess`) and `.gitignore` (ignoring `__pycache__/`, `*.pyc`, `.venv/`, `state/*.db`, `state/*.db-wal`, `state/*.db-shm`, and local env files).
- [ ] 1.2 Create `src/engine.py` defining `AnalysisEngine` and `OpponentEngine` protocols, cross-platform `find_stockfish()`, score helpers (`pack_score`, `eval_delta`, `classify_move`, `line_frames`), preset `LEVELS`, `StockfishAnalysisEngine` (internal `RLock`, `top_moves`, `evaluate_move`, `evaluate_board`, check-safe `null_move_threat`, idempotent `close()`), and `StockfishOpponentEngine` (internal `Lock`, `configure`, `play_move` supporting both preset `LEVELS` and custom Elo/Skill/MultiPV soft-selection configs, idempotent `close()`).

## 2. Reusable Test Doubles and Verification

- [ ] 2.1 Add reusable `FakeAnalysisEngine` and `FakeOpponentEngine` test helpers (e.g. in `src/test_helpers.py`) and comprehensive tests in `src/test_engine.py` covering `classify_move`, `line_frames`, `find_stockfish`, board immutability, check-safe `null_move_threat`, concurrent thread-safety, custom MultiPV opponent selection, clean idempotent shutdown, and real Stockfish integration tests (when a Stockfish binary is present).
- [ ] 2.2 Run `python -B -m unittest discover -s src -q` and confirm all Phase 1 tests pass before stopping for user review.
