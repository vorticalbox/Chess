# Design: Local SQLite Persistence for Games, Plans, Progress, and Learner Profile

## Context

See `proposal.md` for motivation. Currently `ChessCoachSession` holds `self.board`, `self.history`, `self.level`, and `self.model` purely in Python process memory, losing all history when `web_app.py` stops. Upcoming teaching features — saved plan branches, playable move-tree forks, interactive fundamentals lessons, and adaptive skill/difficulty tracking — all depend on durable local storage that works out of the box on Windows, macOS, and Linux with zero setup.

## Goals / Non-Goals

**Goals:**
- Use Python stdlib `sqlite3` exclusively (zero new pip packages).
- Design a clean, normalized-where-helpful + JSON-column-where-flexible schema so Phases 3–8 plug into `CoachStore` cleanly without breaking migrations.
- Support `:memory:` and temporary-file DB paths so unit tests remain fast and completely isolated from the user's real `data/chess_coach.db`.

**Non-Goals:**
- Multi-user accounts, authentication, or remote database sync.
- ORM frameworks (`SQLAlchemy`, `Django ORM`).
- Persisting ephemeral PGN Review tab batch jobs (those remain lightweight in-memory jobs in `PgnReviewManager`).

## Decisions

### 1. Single-file SQLite store (`src/storage.py::CoachStore`)
- **Path resolution**: Read `CHESS_COACH_DB` env var (default `<repo_root>/data/chess_coach.db`; auto-create parent directory unless `:memory:`). Add `data/*.db`, `data/*.db-wal`, `data/*.db-shm` to `.gitignore`.
- **Concurrency**: Guard writes with an internal `threading.RLock()` and configure `PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;` so `ThreadingHTTPServer` worker threads never collide.
- **Migrations**: Maintain a `schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT)` table with an ordered list of pure-SQL migration functions applied inside transactions on `CoachStore.__init__()`.

### 2. Core Schema (v1)
- `learner_profile` (singleton row `id=1`):
  - `estimated_elo INTEGER` (default `800` for brand-new / onboarding learner, updated dynamically in Phase 8)
  - `rating_rd REAL` (uncertainty / rating deviation, starts high e.g. `350.0` and shrinks as games accumulate)
  - `adaptive_enabled INTEGER` (boolean, default `1`)
  - `target_level_json TEXT` (current Stockfish config / Elo target)
  - `onboarding_completed INTEGER` (boolean, default `0`)
  - `focus_summary_json TEXT` (top recurring verified oversight categories & takeaway habits)
  - `updated_at TEXT`
- `games`:
  - `id TEXT PRIMARY KEY` (UUID/short id)
  - `created_at TEXT`, `updated_at TEXT`
  - `human_color TEXT`, `level_key TEXT`, `target_elo INTEGER`
  - `status TEXT` (`active`, `completed`), `result TEXT`, `termination TEXT`
  - `active_branch_id TEXT` (default `'main'`)
  - `pgn_snapshot TEXT`
- `game_branches`:
  - `id TEXT`, `game_id TEXT` (FK `games.id ON DELETE CASCADE`), `PRIMARY KEY (game_id, id)`
  - `parent_branch_id TEXT`, `fork_ply INTEGER`, `label TEXT`
  - `start_fen TEXT`, `root_moves_uci_json TEXT`, `history_json TEXT`
- `plan_branches`:
  - `id TEXT PRIMARY KEY`, `game_id TEXT` (FK), `branch_id TEXT`
  - `ply_index INTEGER`, `start_fen TEXT`, `moves_uci_json TEXT`, `moves_san_json TEXT`
  - `note TEXT`, `holds INTEGER`, `break_ply INTEGER`, `result_json TEXT`, `created_at TEXT`
- `coaching_metrics`:
  - `id INTEGER PRIMARY KEY AUTOINCREMENT`, `game_id TEXT` (FK), `created_at TEXT`
  - `kind TEXT` (`move_grade`, `plan_check`, `game_summary`)
  - `ply INTEGER`, `loss_cp INTEGER`, `grade_code TEXT`, `motif TEXT` (e.g. `hung_piece`, `missed_capture`, `missed_defense`, `allowed_mate`, `hopeful_opponent_move`, `plan_held`)
  - `detail_json TEXT`
- `lesson_progress`:
  - `lesson_id TEXT PRIMARY KEY`, `status TEXT` (`not_started`, `in_progress`, `completed`)
  - `attempts INTEGER`, `completed_at TEXT`, `detail_json TEXT`

### 3. Session lifecycle integration (`ChessCoachSession`)
- `ChessCoachSession.__init__(store=None)` accepts an optional `CoachStore` (defaulting to `CoachStore.from_env()`) so tests can pass `CoachStore(":memory:")` cleanly.
- On startup, if an `active` game exists in SQLite, either auto-load it or expose it cleanly via `GET /api/games` with one-click resume (auto-loading the latest active game when present makes restarting seamless while **New Game** starts a fresh persisted game row without deleting older games).

## Risks / Trade-offs

- **[JSON blobs inside SQLite columns (`history_json`, `result_json`)]** → Storing rich per-ply Stockfish/coach dicts as JSON inside normalized game/branch rows keeps queries fast and schema migrations simple while keeping key analytics fields (`loss_cp`, `grade_code`, `motif`, `holds`, `estimated_elo`) in typed SQL columns for easy aggregation.
- **[Case-sensitivity of `Data/` vs `data/` on Linux]** → Note that the repo currently has `Data/gukesh_sindarov_wcc2026_g6.pgn` (`D` uppercase). Defaulting the DB to a dedicated lowercase path such as `state/chess_coach.db` or respecting an explicit `CHESS_COACH_DB` directory avoids case-collision surprises on macOS/Windows vs Linux — resolve the exact default folder cleanly during implementation and add it to `.gitignore`.
