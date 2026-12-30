# Proposal: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## Why

Phase 5 produces verified `AnalysisEngine` + `python-chess` facts and deterministic templates for user plans. Adding progressive plain-English plan coaching (**Nudge -> Pointer -> Answer**), a standalone Play-tab **Hint** button built on MultiPV-3 and deterministic opponent threat extraction (with a separate **Show me the answer** button), and a strict output verifier delivers the core Socratic coaching experience while preserving the rule that Stockfish and `python-chess` own all chess truth.

## What Changes

- Implement a plan-coaching component providing LLM narration (via the multi-provider LLM transport) for Phase 5 plan-check results in a warm, direct, concise plain-English voice using piece-and-square language (`"their pawn on h3"`), covering motive (only from the user's note, never invented), what goes wrong, what was missed, and one takeaway habit, giving credit only for specific things gotten right.
- Enforce three explicit progressive help levels on plans — **Nudge**, **Pointer**, and **Answer** — where each step requires a user click/request and the backend physically omits the better move from the LLM prompt until **Answer** is requested.
- Implement a Socratic hint component powering the Play tab **Hint** button (usable with or without a plan) using `AnalysisEngine.top_moves(board, k=3)` plus deterministic opponent threat facts (what the opponent's last move attacks/opened, player pieces attacked and undefended, and `AnalysisEngine.null_move_threat()` skipped safely when in check).
- Prompt the LLM to turn those MultiPV-3 lines and threat facts into a 1–2 sentence Socratic question prioritizing immediate danger, shared ideas across top moves, or the problem solved by the only good move — without naming any move, ANY top-3 destination square (even when occupied by an opponent piece), or the player's specific piece to move (general safety questions and opponent piece names without leaking a top-3 destination square are allowed).
- Support up to 3 progressively narrower hints on repeated Hint clicks, paired with a separate **Show me the answer** button that reveals the move only on explicit request.
- Build dedicated deterministic verifiers (`verify_plan_output` and `verify_socratic_hint`) checking every mentioned move, square, and capture against supplied facts/boards, blocking better-move leaks in Nudge/Pointer, and strictly blocking all three MultiPV moves in Hints (notation, destination squares, player piece names, or descriptive phrasing).
- Retry once on verification failure, then fall back cleanly to the Phase 5 plan template or a threat-facts hint template (itself verified against `verify_socratic_hint`), visibly labeled with `fallback: true` / `fallback_reason` and logged via `log_fallback()`.
- Verify across all 5 real-game test positions that hints never reveal any of the top 3 Stockfish moves and that both Plan coaching and Hints work via templates when no LLM is running.

## Capabilities

### New Capabilities

- `plan-coaching`: Progressive 3-step (**Nudge**, **Pointer**, **Answer**) plain-English LLM narration of verified plan-check results with prompt-level withholding of the better move and template fallback.
- `socratic-hint`: MultiPV-3 + deterministic threat-extraction (including check-safe null-move search) Socratic Hint workflow on the Play tab with 3 narrowing levels, a separate **Show me the answer** action, and template fallback.
- `plan-hint-verification`: Dedicated deterministic verifiers for plan prose and Socratic hints enforcing board truthfulness, Nudge/Pointer non-leakage, strict zero-leakage of all 3 MultiPV moves (including all top-3 destination squares) in hints, single retry, and labeled fallback.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New plan-coaching and Socratic-hint components, plus new HTTP endpoints (`POST /api/plan/coach`, `POST /api/hint` supporting `level` 1–3 and `reveal_answer`).
- **Frontend**: Play tab plan card (**Nudge** / **Pointer** / **Answer** buttons), **Hint** button (3 progressive levels) + **Show me the answer** button, and plain fallback badges.
- **Tests**: Plan coaching and Socratic hint unit/integration tests (covering the 5 real-game test positions, leak attempts, retry-once, and no-LLM template mode), plus endpoint and UI tests.
- **Docs**: Plan coaching & Socratic Hint documentation.
- **Out of Scope**: Multi-turn free-form chat, saved plan branches, PGN variation export (Phase 7), playable forks & SVG coach tools (Phase 8), and model fine-tuning.
