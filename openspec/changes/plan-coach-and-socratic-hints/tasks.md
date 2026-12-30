# Tasks: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## 1. Plan Coaching Prompts, Verifier, and Templates

- [ ] 1.1 Create `src/plan_coach.py` implementing `build_plan_coach_prompt(plan_result, level)` for `nudge`, `pointer`, and `answer` (structurally omitting the better move from `nudge` and `pointer`, and explicitly instructing never to invent a motive when `note` is empty), plus deterministic per-level templates (`render_plan_step_template`).
- [ ] 1.2 Implement `verify_plan_output(plan_result, level, text)` and `coach_plan()` (calling `src/llm.chat()`, single retry on failure, `log_fallback()` warning, labeled fallback to template) in `src/plan_coach.py`, validating mentioned moves, squares, and captures against supplied facts/boards and blocking better-move leaks at `nudge`/`pointer`. Verify with unit tests in `src/test_plan_coach.py`.

## 2. Reworked Socratic Hint Engine and Strict Zero-Leakage Verifier

- [ ] 2.1 Create `src/socratic_hint.py` implementing deterministic threat extraction (`extract_threat_facts` using `board.move_stack`, hanging-piece detection, and `AnalysisEngine.null_move_threat()`) and MultiPV-3 collection (`compute_socratic_hint_data` via `AnalysisEngine.top_moves(board, k=3)`).
- [ ] 2.2 Implement Socratic hint prompt construction (levels 1–3 prioritizing immediate danger, shared MultiPV-3 idea, or single-good-move problem), strict `verify_socratic_hint()` (forbidding all 3 MultiPV moves in SAN/UCI, ALL top-3 destination squares even for enemy-occupied squares, candidate player piece names, and descriptive move phrasing while permitting general safety questions and non-leaking opponent piece mentions), deterministic threat-facts template fallback (itself passing `verify_socratic_hint`), single retry, and `reveal_hint_answer()`. Verify with `src/test_socratic_hint.py` including all 5 real-game test positions.

## 3. Backend Endpoints and Play Tab UI

- [ ] 3.1 Add `POST /api/plan/coach` (with per-generation plan caching) and `POST /api/hint` (progressive `level` 1–3 + `reveal_answer: true`, caching `hint_data` per `(generation, fen)`) in `src/web_app.py`. Verify with endpoint tests in `src/test_web_app.py`.
- [ ] 3.2 Update `src/web_ui.html` Play tab to wire progressive **Nudge**, **Pointer**, and **Answer** controls on plan cards, add the progressive **Hint** button (3 narrowing levels, resetting on move/undo/new game/load) + separate **Show me the answer** button, and render plain fallback indicators whenever `fallback: true`. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 6 Verification

- [ ] 4.1 Update `README.md` to document progressive Plan coaching (**Nudge -> Pointer -> Answer**), Socratic **Hint** (3 narrowing levels + **Show me the answer**), and no-LLM template fallback behavior.
- [ ] 4.2 Run `python -B -m unittest discover -s src -q` and `node src/test_web_ui.cjs`, verifying all 5 test positions never leak any of the top 3 moves and both Plan coaching and Hints work with no LLM running, before stopping for user review.
