# Tasks: Local SQLite Persistence for Games, Plans, Progress, and Learner Profile

## 1. SQLite Store and Schema Migrations

- [ ] 1.1 Create `src/storage.py` implementing `CoachStore` over stdlib `sqlite3` (env var `CHESS_COACH_DB`, WAL mode, foreign keys, busy timeout, thread lock, idempotent versioned schema migrations for `learner_profile`, `games`, `game_branches`, `plan_branches`, `coaching_metrics`, and `lesson_progress`) and add local SQLite file patterns to `.gitignore`. Verify with unit tests in `src/test_storage.py` covering fresh DB creation, idempotent re-init, and `:memory:` isolation.
- [ ] 1.2 Implement CRUD and query helpers on `CoachStore` for saving/loading games, mainline/fork branches, plan branches, deterministic coaching metrics, lesson progress, and learner profile summaries. Verify round-trip persistence across store close/reopen using a temporary SQLite file in `src/test_storage.py`.

## 2. Session Integration and History API

- [ ] 2.1 Integrate `CoachStore` into `ChessCoachSession` in `src/web_app.py` (accepting injectable `store` for tests), auto-persisting new games, moves, undos, and graded move metrics, and adding `GET /api/games`, `POST /api/games/load`, and `GET /api/profile`. Verify with restart-recovery and endpoint tests in `src/test_web_app.py`.
- [ ] 2.2 Add a compact Saved Games / Resume picker in `src/web_ui.html` Play tab wired to `GET /api/games` and `POST /api/games/load` so players can reopen past games and review their history/plans after restarting. Verify with `node src/test_web_ui.cjs`.

## 3. Documentation and Verification

- [ ] 3.1 Document local SQLite persistence and `CHESS_COACH_DB` in `README.md`.
- [ ] 3.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`) and confirm zero regressions before stopping for user review.
