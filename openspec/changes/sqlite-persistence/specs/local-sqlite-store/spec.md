# Spec Delta: local-sqlite-store

## Purpose

Provides local SQLite persistence (`CoachStore`) built on Laravel Go's SQLite driver, migrations, and typed Go models for games, playable move-tree branches, saved plans, chat messages, lesson progress, learner skill profile, and verified coaching metrics so teaching state endures across app restarts.

## ADDED Requirements

### Requirement: Automatic SQLite initialization and schema migrations
The backend MUST store persistent state in a local SQLite database via Laravel Go's SQLite driver and migrations (defaulting to a local git-ignored state directory, overridable via `CHESS_COACH_DB`, supporting isolated `:memory:` / temporary databases for tests). On startup, it MUST create the parent directory if missing, enable WAL journaling (for on-disk databases) and foreign keys, and apply idempotent schema migrations automatically.

#### Scenario: First launch creates database cleanly
- **WHEN** `CoachStore` initializes and no SQLite database exists at `CHESS_COACH_DB`
- **THEN** the database and all required tables (`learner_profile`, `games`, `game_branches`, `plan_branches`, `chat_messages`, `coaching_metrics`, `lesson_progress`) are created automatically with a seeded default learner profile

#### Scenario: Restart against existing database is idempotent
- **WHEN** `CoachStore` re-initializes against an already-initialized SQLite database
- **THEN** schema migration completes cleanly without data loss or duplicate seed rows

### Requirement: Durable game, branch, plan, and chat persistence across restarts
`CoachStore` MUST persist games (`active`, `completed`, and reserved unused `abandoned`), mainline and forked `game_branches`, `(game_id, branch_id, ply_index)`-anchored `plan_branches` (with player notes and verified verdicts), and per-game `chat_messages` (with role, position metadata, `ui_actions`, and fallback flags) so closing and reopening the store preserves the full state and `LatestActiveGame` locates the latest unfinished game for automatic startup resume. v1 keeps unfinished games `active` and resumable.

#### Scenario: Close and reopen preserves full game, branches, plans, and chat
- **WHEN** a game with forks, saved plan branches, and chat messages is persisted to an on-disk `CoachStore`, closed, and reopened
- **THEN** `LatestActiveGame` and `LoadGame` return the exact game metadata, branches, plans, and ordered chat messages intact

#### Scenario: Deleting a sandbox fork cascades to fork-anchored plans
- **WHEN** a non-mainline `game_branch` that contains saved `plan_branches` is deleted
- **THEN** foreign-key cascade deletes those fork-anchored plans and chat messages while preserving the mainline and all other forks

### Requirement: Learner profile, verified metrics, and lesson progress storage
`CoachStore` MUST persist the local learner's skill profile (`estimated_elo`, `rating_rd`, `adaptive_enabled`, target level config, `onboarding_completed`, `focus_summary`), deterministic Stockfish `coaching_metrics` (`move_grade`, `plan_check`, `game_summary` with `loss_cp`, `grade_code`, and `motif`), and per-lesson `lesson_progress`, with rolling-window query helpers for adaptive skill estimation and profile summaries.

#### Scenario: Recording and querying verified coaching metrics
- **WHEN** graded move metrics and plan check metrics are recorded for one or more games
- **THEN** `CoachStore` returns them in chronological / rolling-window order linked to their games alongside learner profile summary counts

### Requirement: Safe local-only storage without accounts
SQLite persistence MUST require no user login or external database service, MUST handle concurrent HTTP goroutine writes cleanly without `SQLITE_BUSY` / lock failures under normal use, and MUST keep local SQLite artifacts excluded from version control.

#### Scenario: Concurrent goroutines write safely
- **WHEN** multiple goroutines concurrently save moves, chat messages, and metrics through `CoachStore` under `go test -race`
- **THEN** transactions and SQLite busy timeout prevent lock errors and preserve data integrity
