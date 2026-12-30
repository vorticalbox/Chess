# Proposal: Core Play Web Application and Interactive SVG Board

## Why

With the engine layer, multi-provider LLM client, and local SQLite store in place from Phases 1–3, Phase 4 builds the runnable greenfield Chess Coach web server and interactive SVG board UI. Delivering a complete, clean Play loop — interactive moves vs. Stockfish, deterministic move grading and grounded single-move coaching with plain fallback indicators, pawn promotion picker, Resign and Offer/Claim Draw controls, automatic startup resume + Saved Games picker, and PGN export — establishes the rock-solid interactive foundation for Plan Mode, Socratic Hints, Plan Chat, Move Tree Forking, Lessons, and Adaptive Difficulty in Phases 5–10.

## What Changes

- Implement `ChessCoachSession` (accepting injectable `analysis_engine`, `opponent_engine`, and `store`) and a stdlib `ThreadingHTTPServer` serving the web UI and Play JSON API routes:
  - `GET /api/status`: session state, active board FEN, legal moves map, move history, `generation`, `llm_api`, `default_model`, installed models list, and active game metadata.
  - `POST /api/new_game`: start a new persisted Play game (color, difficulty level), preserving prior games in SQLite.
  - `POST /api/move`: validate and play a human move (including pawn promotion UCI), grade it with `AnalysisEngine` + `classify_move()`, persist move + metric to SQLite, and play the Stockfish reply via `OpponentEngine` if the game is still active.
  - `POST /api/move/coach`: generate grounded single-move coach commentary via the multi-provider LLM adapter (with deterministic template fallback + `fallback` / `fallback_reason`).
  - `POST /api/undo`: undo the last turn pair (or single ply if human moved last) cleanly on the active game and persist to SQLite.
  - `POST /api/resign`: resign the active game (`status="completed"`, `termination="resign"`, result `0-1` or `1-0`).
  - `POST /api/draw`: claim an automatic draw (threefold repetition, 50-move rule, insufficient material) or request mutual draw agreement (accepted when Stockfish evaluation is within drawn bounds `|eval_cp| <= 50` after move 10, completing the game as `1/2-1/2`).
  - `GET /api/games`, `POST /api/games/load`, `GET /api/profile`: list saved games, reopen any past game (incrementing `generation`), and read persistent learner profile summary.
  - `GET /api/pgn`: export the active game as valid PGN parseable by `python-chess`.
- Auto-resume the latest `active` game from SQLite on server startup (falling back to a fresh default game when none exists).
- Build a clean, lightweight HTML/CSS/SVG/JS Play web UI featuring:
  - Crisp SVG chess board with click-to-move, drag-and-drop, board flip, piece-glide animation, check square highlight, and a non-destructive preview-board layer (reused by Phases 5–9).
  - Compact pawn promotion piece picker (`Q`, `R`, `B`, `N`) triggered whenever a pawn moves to the back rank.
  - Move history panel, coaching feed with plain unmistakable fallback badges/banners (`fallback: true` + `fallback_reason`), Saved Games / Resume picker, model/level selectors honoring `LLM_MODEL`, **New Game**, **Undo**, **Resign**, **Draw**, and **Copy/Download PGN**.
- Add comprehensive backend tests (using fake engines + `:memory:` SQLite, plus real Stockfish smoke test when available) and frontend UI logic tests.

## Capabilities

### New Capabilities

- `core-play-app`: Greenfield Play HTTP server and interactive SVG web UI with Stockfish play, move grading, grounded single-move coaching + fallback visibility, promotion picker, Resign/Draw, auto-resume + Saved Games picker, and PGN export.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New web server and Play session layer.
- **Frontend**: New lightweight SVG chess Play UI (zero frontend build step or runtime framework dependencies).
- **Tests**: Backend Play API tests and frontend UI logic tests.
- **Docs**: Quickstart, Stockfish setup, launch instructions, and Play controls in project documentation.
- **Out of Scope**: Plan Mode (Phase 5), Socratic Hints (Phase 6), Plan Chat & Saved Plan Branches (Phase 7), Playable Move Tree Forking & Visual Coach Tools (Phase 8), Fundamentals Lessons (Phase 9), and Adaptive Difficulty Engine (Phase 10).
