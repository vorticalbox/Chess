# Tasks: Interactive Chess Fundamentals Lessons and Guided First Game

## 1. Curriculum Catalog and Deterministic Validator

- [ ] 1.1 Create `src/lessons.py` with the 11-lesson fundamentals curriculum (Pawn, Rook, Bishop, Queen, Knight, King, Castling, Promotion, En Passant, Check escapes, Checkmate vs Stalemate), deterministic `python-chess` move/goal validation, visual highlight/arrow hint payloads, and offline plain-English template feedback (plus optional LLM phrasing when configured). Verify with `src/test_lessons.py` asserting every exercise FEN satisfies `board.is_valid()` and has at least one legal move passing its goal predicate.

## 2. Backend Routes and SQLite Progress Tracking

- [ ] 2.1 Add `GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, and `POST /api/onboarding/skip` in `src/web_app.py`, persisting lesson status in `CoachStore` (`lesson_progress` and `learner_profile.onboarding_completed`) without mutating live Play state. Verify with endpoint and persistence tests in `src/test_web_app.py`.

## 3. Learn UI, Onboarding Flow, and Guided First Game

- [ ] 3.1 Add the **Learn** tab/view and first-launch onboarding prompt (`Start Fundamentals` vs `I already know the rules — Play now`) to `src/web_ui.html`, reusing the existing SVG board and `#annotLayer` for hands-on exercise moves, visual hints, progress indicators, and the one-click **Play Your First Game** transition into lowest-level Stockfish on the Play tab. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Verification

- [ ] 4.1 Update `README.md` with the Fundamentals Lessons & Guided First Game section.
- [ ] 4.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`), verifying all lessons work with no LLM running, before stopping for user review.
