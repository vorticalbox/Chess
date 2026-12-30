# Tasks: Plan Mode (Deterministic Engine Checker and UI)

## 1. Deterministic Plan Checker Engine

- [ ] 1.1 Create `src/plan_checker.py` implementing `check_plan()` on a board copy using existing `search`, `pack`, and `classify_move`, enforcing the 8-ply maximum and move legality, and computing per-player-move grades, `loss_cp`, refutation lines, net material change, and `python-chess` punishing-piece facts (`piece`, `from_square`, `was_last_to_move`). Verify with unit tests in `src/test_plan_checker.py` covering illegal moves, >8 plies, punishing-piece facts, and `was_last_to_move`.
- [ ] 1.2 Add predicted opponent-move classification (`forced`, `best`, `reasonable`, `mistake`), best-reply extraction, plan-vs-best-reply check, first break-point selection (tolerant of sound non-#1 moves), and deterministic move-by-move plain-English template rendering in `src/plan_checker.py`. Verify with unit tests covering forced replies, hopeful opponent mistakes, sound plans that hold, and zero LLM calls.
- [ ] 1.3 Add integration tests in `src/test_plan_checker.py` for all 5 real-game Black test positions from the specification (`f6, Nxe5, fxe5`; `Na5, Qa4, Nxc4`; `c6, Qxc6, bxc6`; `Qxf1+, Kh2, Ng4+`; `Bd3, Qxb7, Qxf1#`), asserting moves, captures, and grades (not exact centipawn scores) and reporting any case where Stockfish disagrees with the author's notes. Verify with `python -B -m unittest src/test_plan_checker.py`.

## 2. Backend HTTP Endpoints

- [ ] 2.1 Add `ChessCoachSession.plan_legal_moves()` (`POST /api/plan/legal`) and `ChessCoachSession.check_plan()` (`POST /api/plan/check`) in `src/web_app.py`, validating `generation`, legality, and 8-ply limit, operating strictly on a board copy, and acquiring `self.engine_lock` without mutating `self.board` or `self.history`. Verify with endpoint tests in `src/test_web_app.py` (including stale generation, illegal move, >8 plies, and live-board invariance).

## 3. Play Tab Plan UI and Show Me Replay

- [ ] 3.1 Add the **Plan** button, `"Planning"` banner, optional `"What are you trying to do?"` text box, **Undo**, **Done**, and **Cancel** controls, and non-destructive `planState` board interaction (legal moves for both sides up to 8 plies via `/api/plan/legal`, never triggering `/api/move`) to the Play tab in `src/web_ui.html`. Verify via `node src/test_web_ui.cjs` that planning never calls `/api/move` and that Cancel/Done/New Game/Undo cleanly restore the live board.
- [ ] 3.2 Render the move-by-move template verdict card for `/api/plan/check` results in the Play coaching panel and implement the **Show me** button to animate the user's line to the break point, play the refutation on the preview board, and return to the real position. Verify with JS UI tests in `src/test_web_ui.cjs`.

## 4. Documentation and Phase 2 Verification

- [ ] 4.1 Document Plan mode (how to plan, note box, Undo/Done/Cancel, template verdicts without an LLM, and Show me replay) in `README.md`.
- [ ] 4.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`), and confirm Plan mode works end-to-end with no LLM server running before stopping for user review.
