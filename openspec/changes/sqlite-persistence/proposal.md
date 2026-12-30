# Proposal: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## Why

An effective chess teacher needs durable memory across restarts: your completed and in-progress games, playable move-tree forks, saved plan branches, per-game coaching chat history, fundamentals lesson progress, and verified Stockfish metrics showing your current strength and recurring blind spots. Building the persistence layer in Phase 3 using Laravel Go's built-in SQLite driver, schema migrations, and typed Go models gives the Play application (Phase 4) and every downstream teaching phase (Phases 5–10) clean local persistence without user accounts or external database servers.

## What Changes

- Define Laravel Go SQLite migrations and typed Go models plus a focused `CoachStore` repository interface (configurable via `CHESS_COACH_DB`, supporting isolated in-memory / per-test SQLite databases for `go test`, and excluded from version control) with WAL mode, foreign keys, and busy timeout enabled.
- Persist all core teaching entities in v1 schema:
  - **`learner_profile`**: estimated skill rating (`estimated_elo`), rating uncertainty (`rating_rd`), adaptive-difficulty toggle, current Stockfish target config, onboarding status (`onboarding_completed`), and aggregated Learner Focus Profile (`focus_summary_json`).
  - **`games`**: active, completed, and reserved abandoned Play games (color, level, target Elo, status, result, termination, active branch id, timestamps, PGN snapshot). v1 keeps unfinished games `active` and resumable.
  - **`game_branches`**: mainline (`main`) and playable move-tree forks (`parent_branch_id`, `fork_ply`, `label`, `start_fen`, `root_moves_uci_json`, `history_json`).
  - **`plan_branches`**: saved checked plans anchored to `(game_id, branch_id, ply_index)` with starting FEN, moves, player note, `holds`, `break_ply`, and full verified result JSON.
  - **`chat_messages`**: per-game coaching conversation log (`game_id`, `branch_id`, `ply_index`, `fen`, `role`, `content`, `ui_actions_json`, `fallback`, `fallback_reason`, `created_at`) so reopening or auto-resuming a game restores its visible conversation cleanly.
  - **`coaching_metrics`**: deterministic Stockfish / Go chess move grades, plan checks, and game summaries (`loss_cp`, `grade_code`, `motif`, `detail_json`).
  - **`lesson_progress`**: per-lesson completion status, attempt counts, and timestamps.
- Provide clean CRUD and query methods on `CoachStore` (`LatestActiveGame` for automatic startup resume, `ListGames`, full game/branch/plan/chat save & load, metrics recording & rolling-window queries, lesson progress, and profile updates).
- Add `go test -race` tests covering fresh DB creation, idempotent migrations, close/reopen persistence, cascading fork-plan deletion, concurrent goroutine writes, and isolated test databases.

## Capabilities

### New Capabilities

- `local-sqlite-store`: Local SQLite persistence via Laravel Go migrations and typed Go models (`CoachStore`) with full CRUD for games, playable branches, saved plans, chat history, lesson progress, learner profile, and verified coaching metrics.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: Laravel Go SQLite migrations, typed models, and `CoachStore` repository package.
- **Downstream specs**: `core-play-app` (Phase 4) wires `CoachStore` into `ChessCoachSession` with auto-resume and `/api/games` / `/api/profile`; Phases 7–10 persist `plan_branches`, `chat_messages`, `game_branches`, `lesson_progress`, and adaptive `learner_profile` / `coaching_metrics` directly through `CoachStore`.
- **Tests**: `go test -race` storage and concurrency tests.
- **Docs**: Document `CHESS_COACH_DB` and local SQLite persistence in project documentation.
- **Out of Scope**: Multi-user accounts/login, cloud sync, and external database servers (Postgres/MySQL).
