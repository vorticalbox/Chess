# Tasks: Core Play Web Application and Interactive SVG Board

## 1. Backend HTTP Server and Play Session

- [ ] 1.1 Create `src/web_app.py` implementing `ChessCoachSession` (injectable `analysis_engine`, `opponent_engine`, `store`, `llm_chat`), automatic startup resume via `store.latest_active_game()`, legal-move serialization (including promotion metadata), `POST /api/new_game`, `POST /api/move` (grading via `AnalysisEngine` + `classify_move`, opponent reply via `OpponentEngine`, SQLite persistence), `POST /api/move/coach` (grounded single-move commentary via `src/llm.py` with verification, 1 retry, and labeled deterministic template fallback), `POST /api/undo`, `POST /api/resign`, `POST /api/draw` (automatic draw claims + Stockfish-gated mutual draw agreement), `GET /api/games`, `POST /api/games/load`, `GET /api/profile`, `GET /api/pgn`, and `GET /api/status` served by `ThreadingHTTPServer`.
- [ ] 1.2 Add comprehensive backend tests in `src/test_web_app.py` using `FakeAnalysisEngine`, `FakeOpponentEngine`, and `CoachStore(":memory:")` covering startup auto-resume across restarts, human moves + grading + opponent replies, pawn promotion UCI, undo, resign, automatic & Stockfish-gated draw offers, Saved Games list/load, stale `generation` rejection, PGN export round-trip with `chess.pgn.read_game()`, and offline no-LLM fallback visibility.

## 2. Single-File HTML/SVG Play SPA

- [ ] 2.1 Create `src/web_ui.html` implementing the clean single-file Play interface: interactive SVG board (click-to-move, drag-and-drop, board flip, check highlight, `sqToGridPos`, `animatePieceGlide`, `previewState`), pawn promotion piece picker (`Q/R/B/N`), move history panel, coaching feed with plain fallback badges (`fallback` + `fallback_reason`), **New Game**, **Undo**, **Resign**, **Draw**, Saved Games / Resume picker, difficulty & model selectors honoring `LLM_MODEL`, and Copy/Download PGN.
- [ ] 2.2 Add frontend logic tests in `src/test_web_ui.cjs` verifying coordinate mapping, promotion picker detection, generation staleness guards, Resign/Draw state handling, Saved Games loading, and plain fallback badge rendering. Verify with `node src/test_web_ui.cjs`.

## 3. Documentation and Verification

- [ ] 3.1 Update `README.md` with installation (`pip install -r requirements.txt`), Stockfish setup, launch instructions (`python -m src.web_app`), and Play UI overview.
- [ ] 3.2 Run `python -B -m unittest discover -s src -q` and `node src/test_web_ui.cjs` and verify end-to-end Play functionality (including with no LLM running) before stopping for user review.
