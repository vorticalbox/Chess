# Proposal: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## Why

An effective chess teacher needs durable memory across restarts: your completed and in-progress games, playable move-tree forks, saved plan branches, per-game coaching chat history, fundamentals lesson progress, and verified Stockfish metrics showing your current strength and recurring blind spots. Adding a zero-dependency local SQLite store (`src/storage.py` over Python's built-in `sqlite3`) in Phase 3 provides the single persistence layer consumed by the greenfield Play app (Phase 4) and every downstream teaching phase (Phases 5–10) without user accounts or external database servers.

## What Changes

- Create `src/storage.py` (`CoachStore`) using Python's stdlib `sqlite3` (defaulting to `state/chess_coach.db`, overridable via `CHESS_COACH_DB`, supporting `:memory:` for tests) with WAL mode, foreign keys, busy timeout, internal `RLock`, and forward-compatible versioned schema migrations (`schema_migrations`).
- Persist all core teaching entities in v1 schema:
  - **`learner_profile`**: estimated skill rating (`estimated_elo`), rating uncertainty (`rating_rd`), adaptive-difficulty toggle, current Stockfish target config, onboarding status (`onboarding_completed`), and aggregated Learner Focus Profile (`focus_summary_json`).
  - **`games`**: active, completed, and abandoned Play games (color, level, target Elo, status, result, termination, active branch id, timestamps, PGN snapshot).
  - **`game_branches`**: mainline (`main`) and playable move-tree forks (`parent_branch_id`, `fork_ply`, `label`, `start_fen`, `root_moves_uci_json`, `history_json`).
  - **`plan_branches`**: saved checked plans anchored to `(game_id, branch_id, ply_index)` with starting FEN, moves, player note, `holds`, `break_ply`, and full verified result JSON.
  - **`chat_messages`**: per-game coaching conversation log (`game_id`, `branch_id`, `ply_index`, `fen`, `role`, `content`, `ui_actions_json`, `fallback`, `fallback_reason`, `created_at`) so reopening or auto-resuming a game restores its visible conversation cleanly.
  - **`coaching_metrics`**: deterministic Stockfish / `python-chess` move grades, plan checks, and game summaries (`loss_cp`, `grade_code`, `motif`, `detail_json`).
  - **`lesson_progress`**: per-lesson completion status, attempt counts, and timestamps.
- Provide clean CRUD and query helpers on `CoachStore` (including `latest_active_game()` for automatic startup resume, `list_games()`, full game/branch/plan/chat save & load, metrics recording & rolling-window queries, lesson progress, and profile updates).
- Add unit tests in `src/test_storage.py` covering fresh DB creation, idempotent migrations, close/reopen file round-trip persistence, concurrent thread writes, and `:memory:` isolation.

## Capabilities

### New Capabilities

- `local-sqlite-store`: Zero-dependency stdlib `sqlite3` persistence layer (`src/storage.py`) with schema migrations and full CRUD for games, playable branches, saved plans, chat history, lesson progress, learner profile, and verified coaching metrics.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/storage.py` (`CoachStore`).
- **Downstream specs**: `core-play-app` (Phase 4) wires `CoachStore` into `ChessCoachSession` with auto-resume and `/api/games` / `/api/profile`; Phases 7–10 persist `plan_branches`, `chat_messages`, `game_branches`, `lesson_progress`, and adaptive `learner_profile` / `coaching_metrics` directly through `CoachStore`.
- **Tests**: New `src/test_storage.py`.
- **Docs**: Document `CHESS_COACH_DB` and `state/chess_coach.db` in `README.md`.
- **Out of Scope**: Multi-user accounts/login, cloud sync, external database servers (Postgres/MySQL), and ORM frameworks.
