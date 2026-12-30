# Spec Delta: post-game-review

## Purpose

Turns every completed mainline game into a concise, Socratic 2–3 turning-point review (`GET /api/games/{id}/review`, `POST /api/games/{id}/review/attempt`) driven by persisted Stockfish `coaching_metrics`, allowing learners to retry critical positions on the board, request non-spoiling Hints, reveal verified lines, or fork straight into playable exploration without altering the finished game or adaptive Elo.

## ADDED Requirements

### Requirement: Deterministic selection of up to 3 game turning points (`GET /api/games/{id}/review`)
For any completed mainline game (`checkmate`, `stalemate`, `draw`, `resign`), `GET /api/games/{id}/review` MUST deterministically select up to 3 turning points from persisted `coaching_metrics` (`blunder` and `mistake` human plies ranked by mate swing and `loss_cp`, excluding garbage-time moves where `|eval_before| > 800 cp` unless a decisive mate swing, preferring spaced plies, and returned in chronological `ply_index` order). Each returned moment MUST include `fen_before`, `played_san`, `grade_code`, `loss_cp`, `motif`, and `legal_moves` from `corentings/chess/v3`, and MUST physically omit `best_san`, `best_uci`, and `best_pv`.

#### Scenario: Completed game with mistakes returns up to 3 spaced moments without spoiling answers
- **WHEN** `GET /api/games/{id}/review` is called for a completed game with 5 mistakes/blunders
- **THEN** the response returns at most 3 moments ordered chronologically, excludes garbage-time moves, and contains zero best-move SAN/UCI strings

#### Scenario: Clean game with no mistakes or blunders
- **WHEN** `GET /api/games/{id}/review` is called for a completed game containing no `mistake` or `blunder` human plies
- **THEN** the server returns `moments: []` with a clear encouraging clean-game summary

### Requirement: Non-spoiling Socratic retry evaluation (`POST /api/games/{id}/review/attempt`)
`POST /api/games/{id}/review/attempt` MUST evaluate a learner's single-move retry (`uci`) or multi-ply retry plan (`moves_uci`, 1–8 plies) on a cloned board copy of `fen_before` using `AnalysisEngine` / `CheckPlan`:
- Accept any practically sound improvement (not `mistake`/`blunder`, and `holds: true` for plans) as `solved: true` without nitpicking sound non-#1 choices.
- Recognize when the learner repeats the original game blunder and invite another try.
- Support progressive non-spoiling Socratic Hints (`request_hint: 1|2|3`) enforced by `VerifySocraticHint()` (strictly banning all top-3 MultiPV moves and destination squares).
- Reveal Stockfish's #1 best move and `LineFrames` replay ONLY when `reveal_answer: true` is explicitly sent.
- Work cleanly offline with deterministic templates labeled `fallback: true` / `fallback_reason` and logged via `LogFallback()`.

#### Scenario: Learner finds a sound alternative move that is not Stockfish #1
- **WHEN** the learner retries a blundered turning point with a legal move graded `good` or `excellent`
- **THEN** `POST /api/games/{id}/review/attempt` marks `solved: true` and returns grounded encouraging feedback

#### Scenario: Learner requests a Hint during Key Moments review
- **WHEN** the learner sends `request_hint: 1` for a turning point
- **THEN** the response passes `VerifySocraticHint()` with zero top-3 move or destination-square leaks

### Requirement: Mainline and adaptive Elo immutability during review
Reviewing key moments, submitting retries, or forking from a turning point MUST NEVER alter the completed game's mainline moves, `result`, `termination`, or `learner_profile.estimated_elo` / `rating_rd`.

#### Scenario: Completing all 3 review retries preserves game result and Elo
- **WHEN** a learner completes all 3 key-moment retries on a finished game
- **THEN** the game's `'main'` branch, result, and SQLite `learner_profile.estimated_elo` remain byte-for-byte unchanged

### Requirement: Interactive React Key Moments walkthrough in the Play workspace
The React UI (`openspec/ui-design.md`) MUST offer **Review Key Moments** on the post-game summary card and on completed games in Saved Games, load that game into the session when needed, highlight the 2–3 turning-point plies on the horizontal Top Move Strip, step through moments on `<ChessBoard previewState>` (routing direct board moves including `Q/R/B/N` promotions to `/api/games/{id}/review/attempt` and never `/api/move`), provide **Hint**, **Plan Mode**, **Reveal Answer** + **Show me**, **Fork from here**, **Next Moment**, and **Exit Review** (`Esc`), and display plain fallback badges whenever `fallback: true`.

#### Scenario: Stepping through Key Moments and exiting via Esc
- **WHEN** the player clicks **Review Key Moments**, retries Moment 1 on the board, clicks **Fork from here** or presses `Esc`
- **THEN** no `/api/move` call is made during review, and exiting restores the completed game view cleanly
