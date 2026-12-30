# Tasks: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## 1. Plan Coaching Prompts, Verifier, and Templates

- [ ] 1.1 Create `src/plan_coach.py` implementing `build_plan_coach_prompt(plan_result, level)` for `nudge`, `pointer`, and `answer` (structurally omitting the better move from `nudge` and `pointer` prompts, and instructing the model never to invent a motive when `note` is empty), plus deterministic per-level templates (`render_plan_step_template`). Verify with unit tests in `src/test_plan_coach.py` asserting prompt non-leakage and no-note handling.
- [ ] 1.2 Implement `verify_plan_output(plan_result, level, text)` and `coach_plan()` (single retry on failure, server warning logging, labeled fallback to template) in `src/plan_coach.py`, validating mentioned moves, squares, and captures against supplied facts/boards and blocking better-move leaks at `nudge`/`pointer`. Verify with unit tests covering valid prose, hallucinated squares/captures, Nudge/Pointer leaks, retry-once success, and retry-exhausted fallback.

## 2. Reworked Socratic Hint Engine and Strict Zero-Leakage Verifier

- [ ] 2.1 Implement deterministic threat extraction (`extract_threat_facts` — last-move attacks/opened lines, attacked undefended player pieces, and null-move Stockfish search skipped when in check) and MultiPV-3 collection in `src/socratic_hint.py` (or `src/plan_coach.py`). Verify with unit tests in `src/test_socratic_hint.py` covering check positions (null-move skipped), non-check threats, and hanging pieces.
- [ ] 2.2 Implement Socratic hint prompt construction (prioritizing immediate danger, shared MultiPV-3 idea, or single-good-move problem across narrowing levels 1–3), strict `verify_socratic_hint()` (blocking all 3 MultiPV moves in notation, destination squares, player piece names, and descriptive phrasing while allowing opponent piece mentions), deterministic threat-facts template fallback, single retry, and `reveal_answer` formatting. Verify with unit tests including all Good/Bad examples from the specification and all 5 real-game test positions (confirming zero move leaks across levels 1–3 and no-LLM template mode).

## 3. Backend Endpoints and Play Tab UI

- [ ] 3.1 Add `POST /api/plan/coach` (with per-generation plan caching so stepping Nudge -> Pointer -> Answer avoids redundant Stockfish runs) and update `POST /api/hint` in `src/web_app.py` to support progressive `level` (1–3) and `reveal_answer: true` while caching MultiPV-3 + threat facts per `(generation, fen)`. Verify with endpoint tests in `src/test_web_app.py`.
- [ ] 3.2 Update `src/web_ui.html` Play tab to wire progressive **Nudge**, **Pointer**, and **Answer** controls on plan cards, update the **Hint** button to step through up to 3 progressively narrower hints per position (resetting on move/undo/new game), add the separate **Show me the answer** button, and render plain fallback indicators whenever `fallback: true`. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 3 Verification

- [ ] 4.1 Update `README.md` to document progressive Plan coaching (**Nudge -> Pointer -> Answer**), the reworked Socratic **Hint** button (3 narrowing levels + **Show me the answer**), and no-LLM template fallback behavior.
- [ ] 4.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`), verifying all 5 test positions never leak any of the top 3 moves and both Plan coaching and Hint work with no LLM running, before stopping for user review.
