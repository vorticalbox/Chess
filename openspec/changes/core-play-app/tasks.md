# Tasks: Core Play Web Application and Interactive SVG Board

## 1. Backend HTTP Server and Play Session

- [ ] 1.1 Implement `ChessCoachSession` (injectable `analysis_engine`, `opponent_engine`, `store`, `llm_chat`), automatic startup resume via `store.latest_active_game()`, legal-move serialization (including promotion metadata), `POST /api/new_game`, `POST /api/move` (grading via `AnalysisEngine` + `classify_move`, opponent reply via `OpponentEngine`, SQLite persistence), `POST /api/move/coach` (grounded single-move commentary via the LLM adapter with verification, 1 retry, and labeled deterministic template fallback), `POST /api/undo`, `POST /api/resign`, `POST /api/draw` (automatic draw claims + Stockfish-gated mutual draw agreement), `GET /api/games`, `POST /api/games/load`, `GET /api/profile`, `GET /api/pgn`, and `GET /api/status` served by `ThreadingHTTPServer`.
- [ ] 1.2 Add comprehensive backend tests using `FakeAnalysisEngine`, `FakeOpponentEngine`, and `CoachStore(":memory:")` covering startup auto-resume across restarts, human moves + grading + opponent replies, pawn promotion UCI, undo, resign, automatic & Stockfish-gated draw offers, Saved Games list/load, stale `generation` rejection, PGN export round-trip with `chess.pgn.read_game()`, and offline no-LLM fallback visibility.

## 2. Interactive SVG Play UI

- [ ] 2.1 Implement the lightweight Play web UI: interactive SVG board (click-to-move, drag-and-drop, board flip, check highlight, coordinate projection, piece-glide animation, preview-board state), pawn promotion piece picker (`Q/R/B/N`), move history panel, coaching feed with plain fallback badges (`fallback` + `fallback_reason`), **New Game**, **Undo**, **Resign**, **Draw**, Saved Games / Resume picker, difficulty & model selectors honoring `LLM_MODEL`, and Copy/Download PGN.
- [ ] 2.2 Add frontend logic tests verifying coordinate mapping, promotion picker detection, generation staleness guards, Resign/Draw state handling, Saved Games loading, and plain fallback badge rendering.

## 3. Documentation and Verification

- [ ] 3.1 Update project documentation with installation, Stockfish setup, launch instructions, and Play UI overview.
- [ ] 3.2 Run the backend and frontend test suites and verify end-to-end Play functionality (including with no LLM running) before stopping for user review.
