# Proposal: Plan Mode (Deterministic Engine Checker and UI)

## Why

Before committing to a real move on the Play tab, a player wants to sketch out what they think will happen — their move, the opponent reply they expect, and their follow-up — and immediately see where their calculation breaks without mutating the live game or depending on an LLM. Building the deterministic Stockfish + `python-chess` plan checker and interactive board planning flow first establishes the verified facts layer that Phase 3's conversational coach will narrate.

## What Changes

- Add a **Plan** mode to the Play tab in `src/web_ui.html` allowing the player to play legal moves for both sides (up to 8 plies) on a non-destructive preview board with a clear "Planning" banner, optional `"What are you trying to do?"` note box, **Undo** (inside the plan), **Done** (submit), and **Cancel** (discard), always returning to the real position without altering game state or triggering Stockfish opponent replies.
- Add `POST /api/plan/check` (and a lightweight read-only legal-move lookup for stepped planning boards) in `src/web_app.py` backed by a new deterministic plan-checking module (e.g. `src/plan_checker.py`) that operates strictly on a copy of `session.board`, uses existing `search`, `pack`, and `classify_move`, and respects `session.engine_lock`.
- Evaluate each user move in the plan (grade, centipawn loss vs best, refutation reply + follow-up line + net material change, and `python-chess` punishing-piece facts including piece type, origin square, and whether it was the last piece to move) and each predicted opponent move (`forced`, `best`, `reasonable`, or `mistake`, plus the best reply and how the plan fares against it).
- Identify the first break point in the plan or conclude that the plan holds (without nitpicking small non-Stockfish-favourite differences that still work), and generate move-by-move plain-English template verdicts requiring no LLM.
- Add a **Show me** replay control on the plan result that animates the user's line on the board, pauses at the break point, plays the refutation, and returns to the real position.
- Add automated unit and integration tests including the 5 real-game Black test positions (asserting moves, captures, and grades rather than fragile exact centipawn scores) and document Plan mode in `README.md`.

## Capabilities

### New Capabilities

- `plan-checker`: Deterministic Stockfish + `python-chess` evaluation of a multi-ply user plan (`POST /api/plan/check`), per-ply user/opponent analysis, break-point detection, and template verdicts.
- `plan-mode-ui`: Interactive Play-tab planning workflow reusing the preview-board pattern, move-by-move verdict display, and **Show me** refutation replay without touching live game state.

### Modified Capabilities

<!-- No existing OpenSpec capabilities exist yet in openspec/specs/. -->

## Impact

- **Backend**: New `src/plan_checker.py` module, new routes (`POST /api/plan/check`, `POST /api/plan/legal`) in `src/web_app.py`.
- **Frontend**: `src/web_ui.html` Play tab controls, planning state machine, verdict card, and **Show me** board replay.
- **Tests**: New `src/test_plan_checker.py` (including the 5 real-game FEN fixtures), `src/test_web_app.py` endpoint tests, and `src/test_web_ui.cjs` UI isolation tests.
- **Docs**: `README.md` Plan mode usage section.
- **Out of Scope**: LLM prose narration, progressive Nudge/Pointer/Answer coaching, Socratic Hint rework (Phase 3), chat/branch persistence (Phase 4), and UI restyling.
