# Spec Delta: local-sqlite-store

## Purpose

Provides zero-dependency local SQLite persistence for games, playable move-tree branches, saved plans, lesson progress, learner skill profile, and verified coaching metrics so teaching state endures across app restarts.

## ADDED Requirements

### Requirement: Automatic SQLite initialization and schema migrations
The backend MUST store persistent state in a local SQLite database using Python's built-in `sqlite3` module (default path `data/chess_coach.db`, overridable via `CHESS_COACH_DB`, supporting `:memory:` for tests). On startup, it MUST create the parent directory if missing, enable WAL journaling and foreign keys, and apply idempotent versioned schema migrations automatically.

#### Scenario: First launch creates database cleanly
- **WHEN** the application starts and no SQLite file exists at `CHESS_COACH_DB`
- **THEN** the database file and all required tables (`learner_profile`, `games`, `game_branches`, `plan_branches`, `coaching_metrics`, `lesson_progress`) are created automatically with a default learner profile

#### Scenario: Restart against existing database is idempotent
- **WHEN** the application restarts against an already-initialized SQLite database
- **THEN** schema migration completes cleanly without data loss or duplicate seed rows

### Requirement: Durable game, branch, and plan persistence across restarts
Every Play game move, undo, saved plan branch (with player note and verified verdict), and playable move-tree fork MUST be persisted to SQLite so restarting the server preserves the full game state and allows resuming or reopening any saved game.

#### Scenario: Restart preserves active game and plans
- **WHEN** a player plays moves and checks a plan with a note, restarts the server, and loads the app
- **THEN** the saved game, its move history, its forks, and its saved plan branches with notes remain intact and retrievable via `GET /api/games` and `POST /api/games/load`

#### Scenario: Resuming a past game restores board and branches cleanly
- **WHEN** the player selects a previously saved game via `POST /api/games/load`
- **THEN** the active session loads that game's board position, move history, forks, and plan branches, increments `generation`, and returns the complete session state

### Requirement: Learner profile, verified metrics, and lesson progress storage
The store MUST persist the local learner's skill profile (estimated rating, confidence, adaptive mode toggle, current Stockfish target level, onboarding status), per-game/per-plan deterministic Stockfish metrics and recurring mistake categories, and per-lesson completion state, exposing a read-only summary at `GET /api/profile`.

#### Scenario: Recording verified coaching metrics
- **WHEN** a move is graded or a plan is checked by Stockfish and `python-chess`
- **THEN** the store records the deterministic metrics (centipawn loss, grade, hold/break status, oversight category) linked to that game and updates the learner's persistent history

#### Scenario: Fetching learner profile summary
- **WHEN** a client requests `GET /api/profile`
- **THEN** the backend returns the persisted learner rating estimate, adaptive settings, completed lessons count, games played, and top recurring coaching focus areas

### Requirement: Safe local-only storage without accounts
SQLite persistence MUST require no user login or external database service, MUST serialize concurrent HTTP worker writes cleanly without `database is locked` failures under normal use, and MUST keep local `.db` files ignored by Git.

#### Scenario: Concurrent requests write safely
- **WHEN** simultaneous Play, Plan, and PGN requests access the store through `ThreadingHTTPServer`
- **THEN** serialized connections and SQLite busy timeout prevent lock errors and preserve data integrity
