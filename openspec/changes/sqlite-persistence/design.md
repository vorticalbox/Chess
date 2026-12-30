# Design: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## Context

This is Phase 3 of the greenfield Go + Laravel Go chess teaching system. Defining the full v1 SQLite schema using Laravel Go's migrations and typed Go models before building the Play web application (Phase 4) ensures that games, move-tree forks, saved plan branches, chat messages, lessons, and adaptive skill metrics are persisted from day one without throwaway in-memory scaffolding.

## Goals / Non-Goals

**Goals:**
- Use Laravel Go's built-in SQLite driver, migrations, and typed Go struct models cleanly.
- Store local state in a dedicated git-ignored local directory by default (configurable via `CHESS_COACH_DB`), avoiding OS case-sensitivity collisions.
- Support isolated `:memory:` / temp-directory SQLite databases so `go test -race` suites stay fast and never touch the user's real database.
- Keep `CoachStore` concurrency-safe under parallel HTTP goroutines.

**Non-Goals:**
- Multi-user accounts, authentication, or remote database sync.

## Decisions

### 1. Laravel Go SQLite store (`CoachStore`)
- **Path resolution**: Read `CHESS_COACH_DB` env var (defaulting to a local git-ignored state directory; auto-create parent directory unless `:memory:`).
- **Concurrency**: Enable `PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;` (skipping WAL on `:memory:` safely), use explicit transactions for multi-row updates, and configure SQLite connection pooling cleanly (`SetMaxOpenConns(1)` for `:memory:` or serialized write discipline) so parallel goroutines never hit `SQLITE_BUSY`.
- **Migrations**: Express all v1 tables and initial `learner_profile` seeding via Laravel Go's schema migration API so startup migration runs idempotently.

### 2. Core Schema (v1)
- `learner_profile` (singleton row `id=1`, seeded automatically on migration):
  - `estimated_elo INTEGER NOT NULL DEFAULT 800`
  - `rating_rd REAL NOT NULL DEFAULT 350.0`
  - `adaptive_enabled INTEGER NOT NULL DEFAULT 1`
  - `target_level_json TEXT`
  - `onboarding_completed INTEGER NOT NULL DEFAULT 0`
  - `focus_summary_json TEXT`
  - `updated_at TEXT NOT NULL`
- `games`:
  - `id TEXT PRIMARY KEY` (short UUID)
  - `created_at TEXT NOT NULL`, `updated_at TEXT NOT NULL`
  - `human_color TEXT NOT NULL`, `level_key TEXT NOT NULL`, `target_elo INTEGER`
  - `status TEXT NOT NULL` (`'active'`, `'completed'`, `'abandoned'`). v1 keeps unfinished games `'active'` and resumable; `'abandoned'` is reserved and unused.
  - `result TEXT` (`'*'`, `'1-0'`, `'0-1'`, `'1/2-1/2'`), `termination TEXT` (`'checkmate'`, `'stalemate'`, `'resign'`, `'draw_agreement'`, `'insufficient_material'`, `'threefold'`, `'fifty_move'`, or `NULL`)
  - `active_branch_id TEXT NOT NULL DEFAULT 'main'`
  - `pgn_snapshot TEXT NOT NULL DEFAULT ''`
- `game_branches`:
  - `game_id TEXT NOT NULL` (FK `games.id ON DELETE CASCADE`)
  - `id TEXT NOT NULL` (`'main'`, `'fork-1'`, ...)
  - `PRIMARY KEY (game_id, id)`
  - `parent_branch_id TEXT`, `fork_ply INTEGER NOT NULL DEFAULT 0`, `label TEXT NOT NULL`
  - `start_fen TEXT NOT NULL`, `root_moves_uci_json TEXT NOT NULL`, `history_json TEXT NOT NULL`
- `plan_branches`:
  - `id TEXT PRIMARY KEY`
  - `game_id TEXT NOT NULL`, `branch_id TEXT NOT NULL` (FK `(game_id, branch_id)` -> `game_branches(game_id, id) ON DELETE CASCADE`)
  - `ply_index INTEGER NOT NULL`, `start_fen TEXT NOT NULL`
  - `moves_uci_json TEXT NOT NULL`, `moves_san_json TEXT NOT NULL`
  - `note TEXT NOT NULL DEFAULT ''`
  - `holds INTEGER NOT NULL`, `break_ply INTEGER`, `result_json TEXT NOT NULL`, `created_at TEXT NOT NULL`
- `chat_messages`:
  - `id INTEGER PRIMARY KEY AUTOINCREMENT`
  - `game_id TEXT NOT NULL` (FK `games.id ON DELETE CASCADE`)
  - `branch_id TEXT NOT NULL DEFAULT 'main'` (FK `(game_id, branch_id)` -> `game_branches(game_id, id) ON DELETE CASCADE`)
  - `ply_index INTEGER NOT NULL DEFAULT 0`
  - `fen TEXT NOT NULL`
  - `role TEXT NOT NULL` (`'user'`, `'coach'`, `'divider'`)
  - `content TEXT NOT NULL`
  - `ui_actions_json TEXT NOT NULL DEFAULT '[]'`
  - `fallback INTEGER NOT NULL DEFAULT 0`
  - `fallback_reason TEXT NOT NULL DEFAULT ''`
  - `created_at TEXT NOT NULL`
- `coaching_metrics`:
  - `id INTEGER PRIMARY KEY AUTOINCREMENT`
  - `game_id TEXT NOT NULL` (FK `games.id ON DELETE CASCADE`)
  - `created_at TEXT NOT NULL`
  - `kind TEXT NOT NULL` (`'move_grade'`, `'plan_check'`, `'game_summary'`)
  - `ply INTEGER`, `loss_cp INTEGER`, `grade_code TEXT`, `motif TEXT`
  - `detail_json TEXT NOT NULL DEFAULT '{}'`
    - `move_grade` detail stores `fen_before`, `eval_before_cp`, `played_san`, and `played_uci` so Phase 11 can review without replaying from scratch
    - `game_summary` detail stores `estimated_elo_after`, `rating_rd_after`, `target_elo`, and `acpl` so Phase 10 can render a rating trend
- `lesson_progress`:
  - `lesson_id TEXT PRIMARY KEY`
  - `status TEXT NOT NULL DEFAULT 'not_started'` (`'not_started'`, `'in_progress'`, `'completed'`)
  - `attempts INTEGER NOT NULL DEFAULT 0`
  - `completed_at TEXT`, `detail_json TEXT NOT NULL DEFAULT '{}'` (`exercise_index` for mid-lesson resume)

### 3. Startup resume and game-scoped deletion rules
- `LatestActiveGame(ctx)` returns the most recently updated game where `status == 'active'` so `ChessCoachSession` (Phase 4) automatically resumes the player's latest unfinished game on startup (including its active branch, move tree, saved plans, and visible chat log).
- Starting a **New Game** inserts a new `games` row without deleting prior games, their plans, or their chat history; older unfinished games remain resumable in Saved Games (and do not trigger Elo rating updates unless completed via checkmate, draw, or resign).
- Deleting a sandbox `game_branch` cascades cleanly to any `plan_branches` and `chat_messages` anchored inside that fork via SQLite foreign keys.

## Risks / Trade-offs

- **[JSON columns inside SQLite (`history_json`, `result_json`, `ui_actions_json`)]** → Typed Go structs marshaled cleanly via `encoding/json` keep rich per-ply Stockfish/coach payloads easy to evolve while keeping analytics fields (`loss_cp`, `grade_code`, `motif`, `holds`, `estimated_elo`, `status`) in typed SQL columns for clean queries.
- **[Cascading delete of fork-anchored plans]** → Referencing `(game_id, branch_id)` with `ON DELETE CASCADE` guarantees deleting a sandbox fork never leaves orphaned plan rows.
