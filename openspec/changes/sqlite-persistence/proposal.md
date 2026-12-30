# Proposal: Local SQLite Persistence for Games, Plans, Progress, and Learner Profile

## Why

An effective chess teacher needs memory across sessions: your completed and in-progress games, the plans and forks you explored, which fundamentals lessons you have finished, and the verified Stockfish metrics showing your current strength and recurring blind spots. Adding a zero-dependency local SQLite store (using Python's built-in `sqlite3`) keeps all teaching state durable on disk across restarts without introducing user accounts or external database servers.

## What Changes

- Add a dedicated local storage module (`src/storage.py`) using Python's stdlib `sqlite3` (defaulting to `data/chess_coach.db`, configurable via `CHESS_COACH_DB`, supporting `:memory:` for tests) with WAL mode and forward-compatible schema versioning (`schema_migrations`).
- Persist core teaching entities automatically:
  - **Learner profile**: estimated skill rating, rating confidence/uncertainty, adaptive-difficulty preference, target Stockfish level, and onboarding status.
  - **Games, move trees, and plan branches**: active and completed Play games (color, level, result, timestamps), mainline and forked move branches, saved plan branches with player notes and verified verdicts, and per-game PGN snapshots.
  - **Verified coaching metrics & observations**: deterministic Stockfish/`python-chess` stats per game and per plan (centipawn loss, grade counts, plan hold/break rates, tactical oversight categories such as hanging pieces or missed recaptures, and concise takeaway habits).
  - **Lesson progress**: completion and mastery state for interactive fundamentals lessons.
- Wire `ChessCoachSession` in `src/web_app.py` to auto-persist game state, plans, and forks to SQLite, auto-resume the latest unfinished game on startup (or start fresh cleanly), and expose lightweight endpoints (`GET /api/games`, `POST /api/games/load`, `GET /api/profile`) so the Play UI can browse and reopen past games and view persistent progress.
- Keep zero accounts/auth and ensure `.gitignore` ignores local `*.db` / `*.db-wal` / `*.db-shm` files so personal game databases are never accidentally committed.

## Capabilities

### New Capabilities

- `local-sqlite-store`: Zero-dependency stdlib `sqlite3` persistence layer with schema migrations, game/branch/plan/lesson/profile storage, automatic session resume, and past-game history browsing.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/storage.py` (`CoachStore`), integration in `src/web_app.py` (`ChessCoachSession` persistence hooks + `GET /api/games`, `POST /api/games/load`, `GET /api/profile`), and `.gitignore` entry for local SQLite files.
- **Frontend**: Lightweight "Saved Games / Resume" selector in `src/web_ui.html` Play tab.
- **Tests**: New `src/test_storage.py` (schema migrations, round-trip persistence, restart recovery, `:memory:` isolation) plus `src/test_web_app.py` persistence tests.
- **Docs**: Document `CHESS_COACH_DB` and local SQLite persistence in `README.md`.
- **Out of Scope**: Multi-user accounts/login, cloud sync, external database servers (Postgres/MySQL), and UI restyling.
