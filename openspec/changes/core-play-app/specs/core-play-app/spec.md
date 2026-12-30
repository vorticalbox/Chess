# Spec Delta: core-play-app

## Purpose

Delivers the runnable greenfield Laravel Go Chess Coach web server and Inertia + React + TypeScript SVG Play UI, integrating the Go engine abstraction, `CoachLLM` adapter, and SQLite `CoachStore` with interactive Stockfish play, move grading, grounded coaching with fallback visibility, pawn promotion selection, Resign/Draw completion, startup auto-resume, Saved Games browsing, and PGN export.

## ADDED Requirements

### Requirement: Interactive Play session with Stockfish grading and opponent reply
The Laravel Go backend MUST expose `GET /` (Inertia Play page), `GET /api/status`, `POST /api/new_game`, `POST /api/model`, `POST /api/move`, `POST /api/move/coach`, and `POST /api/undo` backed by `AnalysisEngine`, `OpponentEngine`, `CoachStore`, and `CoachLLM`. Every human move MUST be validated by `corentings/chess/v3`, graded via `AnalysisEngine` + `ClassifyMove`, persisted to SQLite alongside its `coaching_metrics` row (`detail_json` including `fen_before` and `eval_before_cp`), and replied to by `OpponentEngine` when the game remains active. After every move the backend MUST detect checkmate, stalemate, insufficient material, threefold repetition, and the fifty-move rule, complete the game, and block further moves. `GET /api/status` MUST include White-POV `board_eval`, captured-piece lists, `material_delta`, `human_color`, and completion fields. Stale `generation` requests MUST be rejected with HTTP 400. The HTTP server MUST bind to `127.0.0.1`.

#### Scenario: Playing a legal human move and receiving graded feedback + opponent reply
- **WHEN** the player submits a legal move via `POST /api/move` with the active `generation`
- **THEN** the backend grades the move deterministically, saves the updated game and metric to SQLite, plays Stockfish's reply (if game is not over), and returns the updated state including legal moves for the next turn

#### Scenario: Human plays Black and Stockfish opens
- **WHEN** the player starts a new game as Black
- **THEN** `OpponentEngine` plays White's first move, the board orients to Black, and Undo stays disabled until the human has moved

#### Scenario: Checkmate completes the game
- **WHEN** a legal move delivers checkmate
- **THEN** the game is marked `completed` with `termination: "checkmate"` and the matching `1-0` or `0-1` result, further moves are blocked, and PGN export records that result

#### Scenario: Pawn promotion move via promotion picker
- **WHEN** a player moves a pawn to the 8th/1st rank in the UI and selects Knight (`n`) or Queen (`q`) in the promotion picker
- **THEN** the UI submits the 5-character UCI move (e.g. `e7e8q`) and the backend validates and executes the chosen promotion cleanly

#### Scenario: Grounded move coaching with plain fallback visibility
- **WHEN** `POST /api/move/coach` runs while no LLM server is reachable or the LLM fails verification
- **THEN** the backend returns a deterministic coaching template with `fallback: true` and `fallback_reason`, logs the cause via `log/slog`, and the React UI displays a plain fallback badge on the coaching card

### Requirement: Explicit Resign and Offer/Claim Draw controls
The backend and Play UI MUST provide **Resign** (`POST /api/resign`) and **Offer/Claim Draw** (`POST /api/draw`) actions on active games so players can cleanly conclude games for persistent history and adaptive skill updates.

#### Scenario: Player resigns an active game
- **WHEN** the player clicks **Resign** (`POST /api/resign`)
- **THEN** the game is marked `status: "completed"`, `termination: "resign"`, with the opponent awarded the win (`0-1` or `1-0`), persisted to SQLite, and further moves are blocked until a new game starts

#### Scenario: Claiming an automatic draw or agreeing to a drawn position
- **WHEN** the player clicks **Draw** (`POST /api/draw`) in a threefold/50-move/insufficient-material position, or after move 10 when Stockfish evaluates the position within `|eval_cp| <= 50`
- **THEN** the game completes with `result: "1/2-1/2"`, persisted to SQLite; otherwise the draw offer is politely declined and the game remains active

### Requirement: Automatic startup resume and Saved Games browsing
On startup, `ChessCoachSession` MUST automatically resume the latest `active` game from SQLite when one exists (restoring its position, history, branches, saved plans, and chat log). The backend MUST expose `GET /api/games`, `POST /api/games/load`, and `GET /api/profile`, and the Play UI MUST provide a Saved Games / Resume picker to reopen any past game cleanly.

#### Scenario: Server restarts while a game is in progress
- **WHEN** the player plays moves, restarts the server, and opens the Play page
- **THEN** the server automatically loads the latest `active` game from SQLite with its exact board position, move history, and persisted coaching cards intact

#### Scenario: Loading a previously saved game
- **WHEN** the player selects an older game in the Saved Games picker (`POST /api/games/load`)
- **THEN** the session loads that game cleanly, increments `generation`, and returns its full state

### Requirement: Valid PGN export and Inertia + React + TypeScript SVG board
The backend MUST expose `GET /api/pgn` returning valid PGN parseable by `corentings/chess/v3`. The React + TypeScript Play UI MUST follow `openspec/ui-design.md` Phase 4 chrome (2-column Board-left + Coach-right workspace, horizontal Past Moves strip across the top with click-to-preview, Dark Slate Studio + Warm Walnut/Cream theme, toggleable Eval Bar OFF by default driven by server `board_eval`, server-provided captured pieces & material delta, keyboard shortcuts, muteable Web Audio cues, White/Black New Game picker, and model selector via `POST /api/model`) and render an interactive SVG board with click-to-move, drag-and-drop, board flip, piece-glide animation, and a non-destructive preview-board layer, honoring `LLM_MODEL` by default while keeping all chess rules on the Go backend.

#### Scenario: Exporting PGN for a played game
- **WHEN** the player requests `GET /api/pgn` or clicks Copy/Download PGN
- **THEN** the exported PGN parses cleanly via `corentings/chess/v3` with accurate headers, moves, and result
