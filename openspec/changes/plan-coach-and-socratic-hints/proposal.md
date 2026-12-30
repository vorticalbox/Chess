# Proposal: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## Why

Phase 2 produces verified Stockfish + `python-chess` facts and deterministic templates for user plans, while the Play tab's current Hint button only inspects a single move and can feel mechanical or overly direct. Adding progressive plain-English plan coaching (**Nudge -> Pointer -> Answer**), reworking the Play tab **Hint** button into a Socratic threat-and-idea questioner (with a separate **Show me the answer** button), and enforcing a dedicated plan/hint output verifier delivers the core coaching experience without ever breaking the rule that Stockfish and `python-chess` own all chess truth.

## What Changes

- Add LLM narration for Phase 2 plan-check results with a warm, direct, short plain-English voice using piece-and-square language (`"their pawn on h3"`), covering motive (only from the user's note, never invented), what goes wrong, what was missed, and one takeaway habit, giving credit only for specific things gotten right.
- Enforce three explicit progressive help levels on plans — **Nudge**, **Pointer**, and **Answer** — where each step requires a user click/request and the backend physically omits the better move from the LLM prompt until **Answer** is requested.
- Rework the Play tab **Hint** button (usable without a plan) to compute Stockfish MultiPV 3 (scores and short lines) plus deterministic opponent threat facts (what the opponent's last move attacks/opened, player pieces attacked and undefended, and a null-move threat search skipped when in check).
- Prompt the LLM to turn those MultiPV 3 lines and threat facts into a 1–2 sentence Socratic question prioritizing immediate danger, shared ideas across top moves, or the problem solved by the only good move, without naming any move, destination square, or player piece to move (opponent pieces are allowed).
- Support up to 3 progressively narrower hints on repeated Hint clicks, paired with a separate **Show me the answer** button that reveals the move only on explicit request.
- Build a dedicated output verifier for plans and hints (separate from single-move `verify_strategic_output()`), verifying every mentioned move, square, and capture against supplied facts/boards, blocking better-move leaks in Nudge/Pointer, and strictly blocking all three MultiPV moves in Hints (notation, destination squares, player piece names, or descriptive phrasing).
- Retry once on verification failure, then fall back cleanly to the Phase 2 plan template or a threat-facts hint template, visibly labeled as a fallback and logged on the server.
- Verify on all 5 real-game test positions that hints never reveal any of the top 3 Stockfish moves and that both Plan coaching and Hints work via templates when no LLM is running.

## Capabilities

### New Capabilities

- `plan-coaching`: Progressive 3-step (**Nudge**, **Pointer**, **Answer**) plain-English LLM narration of verified plan-check results with prompt-level withholding of the better move and template fallback.
- `socratic-hint`: MultiPV-3 + deterministic threat-extraction (including null-move search) Socratic Hint workflow on the Play tab with 3 narrowing levels, a separate **Show me the answer** action, and template fallback.
- `plan-hint-verification`: Dedicated deterministic verifier for plan prose and Socratic hints enforcing board truthfulness, Nudge/Pointer non-leakage, zero-leakage of all 3 MultiPV moves in hints, single retry, and labeled fallback.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/plan_coach.py` (or `src/plan_coach.py` + `src/socratic_hint.py`), new/updated endpoints in `src/web_app.py` (`POST /api/plan/coach`, updated `POST /api/hint` with `level` and `reveal_answer` support).
- **Frontend**: `src/web_ui.html` Play tab plan card (**Nudge** / **Pointer** / **Answer** buttons), reworked **Hint** button (3 progressive levels) + **Show me the answer** button, plain fallback badges.
- **Tests**: New `src/test_plan_coach.py` and `src/test_socratic_hint.py` (covering the 5 real-game test positions, leak attempts, retry-once, and no-LLM template mode), plus updated `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` Plan mode & Hint documentation.
- **Out of Scope**: Multi-turn free-form chat, saved plan branches, PGN variation export (Phase 4), model fine-tuning, and UI restyling.
