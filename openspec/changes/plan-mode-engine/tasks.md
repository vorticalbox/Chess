# Tasks: Plan Mode (Deterministic Engine Checker and UI)

## 1. Deterministic Plan Checker Engine

- [ ] 1.1 Create `src/plan_checker.py` implementing `check_plan(analysis_engine, board_copy, uci_moves, note="", nodes=35000)` over `AnalysisEngine`, `classify_move`, and `line_frames`, enforcing 1–8 plies, legality, and game-over stop, and computing per-player-move grades, `loss_cp`, refutation lines, net material change, and `python-chess` punishing-piece facts (`piece`, `from_square`, `was_last_to_move`).
- [ ] 1.2 Add predicted opponent-move classification (`forced`, `best`, `reasonable`, `mistake`), best-reply extraction, plan-vs-best-reply evaluation, first break-point selection (tolerant of sound non-#1 moves and setting `opponent_had_better` cleanly when move 1 holds despite a hopeful opponent reply), and deterministic move-by-move plain-English template rendering (`render_plan_templates`).
- [ ] 1.3 Add unit tests (with `FakeAnalysisEngine`) and real Stockfish integration tests in `src/test_plan_checker.py` covering 1-ply plans, >8 plies, illegal moves, game-over stop, punishing-piece facts, `was_last_to_move`, and all 5 real-game Black test positions (`f6, Nxe5, fxe5`; `Na5, Qa4, Nxc4`; `c6, Qxc6, bxc6`; `Qxf1+, Kh2, Ng4+`; `Bd3, Qxb7, Qxf1#`), asserting moves, captures, and grades (not fragile exact cp scores).

## 2. Backend HTTP Endpoints

- [ ] 2.1 Add `ChessCoachSession.plan_legal_moves()` (`POST /api/plan/legal`) and `ChessCoachSession.check_plan()` (`POST /api/plan/check`) in `src/web_app.py`, validating `generation`, legality, and 1–8 ply bounds, operating strictly on a board copy via `AnalysisEngine`, recording `plan_check` metrics in `CoachStore`, and never mutating `self.board` or `self.history`. Verify with endpoint tests in `src/test_web_app.py`.

## 3. Play Tab Plan UI and Show Me Replay

- [ ] 3.1 Add the **Plan** button, `"Planning"` banner, optional `"What are you trying to do?"` text box, **Undo**, **Done**, and **Cancel** controls, and non-destructive `planState` board interaction (legal moves for both sides 1–8 plies via `/api/plan/legal`, shared pawn promotion picker, automatic stop on checkmate/stalemate, never calling `/api/move`) to `src/web_ui.html`. Verify via `node src/test_web_ui.cjs`.
- [ ] 3.2 Render the move-by-move template verdict card for `/api/plan/check` results in the Play coaching panel and implement **Show me** replay animating the user's line to the break point, playing the refutation, and returning cleanly to the real position. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 5 Verification

- [ ] 4.1 Document Plan mode in `README.md`.
- [ ] 4.2 Run `python -B -m unittest discover -s src -q` and `node src/test_web_ui.cjs` and confirm Plan mode works end-to-end with no LLM server running before stopping for user review.
