# Design: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## Context

See `proposal.md` for motivation. This is Phase 3 of the greenfield chess teaching system. Defining the full v1 SQLite schema and `CoachStore` API before building `src/web_app.py` (Phase 4) ensures that games, move-tree forks, saved plan branches, chat messages, lessons, and adaptive skill metrics are persisted from day one with zero in-memory-only throwaway code.

## Goals / Non-Goals

**Goals:**
- Use Python stdlib `sqlite3` exclusively (zero new pip packages).
- Use `state/chess_coach.db` as the default path (avoids any case-sensitivity issues on macOS/Windows vs Linux and stays cleanly ignored by `.gitignore`).
- Support `:memory:` and temporary-file DB paths so unit tests remain fast and completely isolated from the user's real database.
- Keep `CoachStore` thread-safe under `ThreadingHTTPServer`.

**Non-Goals:**
- Multi-user accounts, authentication, or remote database sync.
- ORM frameworks (`SQLAlchemy`, `Django ORM`).

## Decisions

### 1. Single-file SQLite store (`src/storage.py::CoachStore`)
- **Path resolution**: Read `CHESS_COACH_DB` env var (default `<repo_root>/state/chess_coach.db`; auto-create parent directory unless `:memory:`).
- **Concurrency**: Maintain a connection guarded by an internal `threading.RLock()` (with `check_same_thread=False`), enabling `PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;` (skipping WAL on `:memory:` safely).
- **Migrations**: Maintain `schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT)` with an ordered list of pure-SQL migration functions applied atomically inside transactions on `CoachStore.__init__()`.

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
  - `status TEXT NOT NULL` (`'active'`, `'completed'`, `'abandoned'`)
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
  - `branch_id TEXT NOT NULL DEFAULT 'main'`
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
- `lesson_progress`:
  - `lesson_id TEXT PRIMARY KEY`
  - `status TEXT NOT NULL DEFAULT 'not_started'` (`'not_started'`, `'in_progress'`, `'completed'`)
  - `attempts INTEGER NOT NULL DEFAULT 0`
  - `completed_at TEXT`, `detail_json TEXT NOT NULL DEFAULT '{}'`

### 3. Startup resume and game-scoped deletion rules
- `latest_active_game()` returns the most recently updated game where `status == 'active'` so `ChessCoachSession` (Phase 4) automatically resumes the player's latest unfinished game on startup (including its active branch, move tree, saved plans, and visible chat log).
- Starting a **New Game** inserts a new `games` row without deleting prior games, their plans, or their chat history; older unfinished games remain resumable in Saved Games (and do not trigger Elo rating updates unless completed via checkmate, draw, or resign).
- Deleting a sandbox `game_branch` cascades cleanly to any `plan_branches` anchored inside that fork via SQLite foreign keys.

## Risks / Trade-offs

- **[JSON blobs inside SQLite columns (`history_json`, `result_json`, `ui_actions_json`)]** → Keeps rich per-ply Stockfish/coach dicts easy to evolve while keeping analytics fields (`loss_cp`, `grade_code`, `motif`, `holds`, `estimated_elo`, `status`) in typed SQL columns for clean queries.
- **[Cascading delete of fork-anchored plans]** → Referencing `(game_id, branch_id)` with `ON DELETE CASCADE` guarantees deleting a sandbox fork never leaves orphaned plan rows.
