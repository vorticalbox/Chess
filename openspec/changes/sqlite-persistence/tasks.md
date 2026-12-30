# Tasks: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## 1. SQLite Store and Schema Migrations

- [ ] 1.1 Create `src/storage.py` implementing `CoachStore` over stdlib `sqlite3` (env var `CHESS_COACH_DB`, default `state/chess_coach.db`, `:memory:` support, WAL mode, foreign keys, busy timeout, internal `RLock`, idempotent versioned schema migrations for `learner_profile`, `games`, `game_branches`, `plan_branches`, `chat_messages`, `coaching_metrics`, and `lesson_progress`).
- [ ] 1.2 Implement CRUD and query helpers on `CoachStore` for saving/loading games (`latest_active_game()`, `list_games()`, `load_game()`, `save_game()`), mainline/fork `game_branches` (including cascading fork deletion), `plan_branches`, `chat_messages`, deterministic `coaching_metrics` (with rolling-window queries), `lesson_progress`, and `learner_profile` summaries.

## 2. Unit Tests, Documentation, and Verification

- [ ] 2.1 Add thorough unit tests in `src/test_storage.py` covering fresh DB creation, idempotent re-init, `:memory:` isolation, full round-trip persistence across close/reopen using a temporary file (games, branches, plans, chat messages, metrics, lessons, profile), cascading fork-plan deletion, `latest_active_game()` selection, and concurrent multi-threaded writes.
- [ ] 2.2 Document `CHESS_COACH_DB` and `state/chess_coach.db` in `README.md`.
- [ ] 2.3 Run `python -B -m unittest discover -s src -q` and confirm all Phase 1–3 tests pass before stopping for user review.
