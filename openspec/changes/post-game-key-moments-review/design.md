# Design: Post-Game "Key Moments" Socratic Review

## Context

This is Phase 11 of the greenfield Go + Laravel Go chess teaching system. By Phase 10, every human move in a completed mainline game already has a deterministic Stockfish `move_grade` metric (`ply`, `loss_cp`, `grade_code`, `motif`, `detail_json`) persisted in SQLite `coaching_metrics`, and the UI follows `openspec/ui-design.md` (horizontal Top Move Strip + 2-column Board-left / Coach-right layout with non-destructive `previewState`).

## Goals / Non-Goals

**Goals:**
- Reuse persisted `coaching_metrics` so opening **Review Key Moments** is instantaneous without re-running Stockfish across the whole game.
- Teach actively through Socratic retry: let the learner *try to find a better move or plan* on the board before ever revealing Stockfish's #1 answer.
- Accept any practically sound retry (consistent with Phase 5's non-nitpicky threshold) rather than demanding only Stockfish's `#1` choice.
- Guarantee 100% immutability of the completed game's mainline history, result, and adaptive Elo rating.

**Non-Goals:**
- Importing external PGN/FEN games from outside the app.
- Re-running adaptive `UpdateSkillEstimate()` based on review retries.

## Decisions

### 1. Deterministic `KeyMomentsSelector`
- Reads the completed game's `'main'` branch (`game_branches`) and its `move_grade` rows from `coaching_metrics` (`CoachStore`).
- Rejects non-completed or missing games cleanly with HTTP 400/404.
- Uses persisted `move_grade.detail_json.fen_before` and `eval_before_cp` from Phase 4; if those fields are missing, reconstruct `fen_before` by replaying the `'main'` branch.
- **Candidate filtering**:
  - Keep human plies where `grade_code` is `"blunder"` or `"mistake"` (or decisive missed/allowed mate swing).
  - Exclude garbage-time plies where `|eval_before_cp| > 800` (already completely won/lost before the move), unless the move threw away a forced checkmate or hung mate-in-1.
- **Ranking & spacing (up to 3 moments)**:
  - Rank candidates by severity (`allowed_mate` / `missed_mate` > `loss_cp` descending).
  - Greedily select up to 3 moments preferring at least 4 plies separation from already-selected moments so the learner reviews distinct phases/ideas instead of 3 consecutive plies of the same tactical collapse (falling back to closer plies only if fewer than 3 spaced candidates exist).
  - Return the final 0–3 moments sorted chronologically (`ply_index` ascending) so the walkthrough follows the natural arc of the game.
- **Zero-mistake / clean games**: If 0 candidates qualify, return `moments: []` and a deterministic congratulatory summary (`"Clean game — no major blunders or mistakes to review."`).

### 2. Socratic Non-Spoiling Contract (`GET /api/games/{id}/review` & `POST /api/games/{id}/review/attempt`)
- `GET /api/games/{id}/review` returns per moment:
  - `moment_index`, `ply_index`, `move_number`, `fen_before`, `last_move_before`, `played_san`, `played_uci`, `grade_code`, `loss_cp`, `motif`, `legal_moves` (promotion-aware map for `fen_before`), and a non-spoiling prompt (e.g. `"On move 14 you played Ng4+, which ran into trouble. Can you spot a stronger move or plan here?"`).
  - Physically omits `best_san`, `best_uci`, and `best_pv` from the payload.
- `POST /api/games/{id}/review/attempt` accepts `{ moment_index, uci?, moves_uci?, reveal_answer?: bool, request_hint?: int }`:
  - **Direct retry (`uci`) or multi-ply retry (`moves_uci`, 1–8 plies)**:
    - Validates legality on a cloned `chess.Position` from `fen_before` via `corentings/chess/v3`.
    - If the learner repeats `played_uci`, returns gentle specific feedback noting that was the move played in the game and inviting another try.
    - Evaluates single move via `AnalysisEngine.TopMoves(..., 1, ...)` + `AnalysisEngine.EvaluateMove(...)` + `ClassifyMove(...)` (or multi-ply line via `CheckPlan`).
    - Marks `solved: true` whenever the retry is practically sound (`grade.Code` not in `("mistake", "blunder")` / `CheckPlan.Holds == true`), even if it isn't Stockfish's `#1` choice!
    - Generates concise grounded feedback via `CoachLLM` (verified by `VerifyPlanOutput`, 1 retry, deterministic template fallback with `fallback: true`, `fallback_reason`, `LogFallback`).
  - **Socratic Hint (`request_hint: 1|2|3`)**:
    - Delegates straight to Phase 6's `GenerateSocraticHint` on `fen_before`, enforcing the strict zero-leakage verifier (banning all top-3 MultiPV moves and ALL top-3 destination squares).
  - **Explicit Reveal (`reveal_answer: true`)**:
    - Returns the verified #1 move (`best_san`, `best_uci`), refutation of `played_san`, and `LineFrames` for **Show me** replay on `<ChessBoard previewState>`.
- **Immutability**: Never modifies `games.result`, `games.termination`, `'main'` `game_branches`, or `learner_profile.estimated_elo`.

### 3. React + TypeScript Key Moments UX (`openspec/ui-design.md`)
- Entry points: **"Review Key Moments"** button on the post-game summary card and on completed games in Saved Games.
- **Top Move Strip integration**: Key-moment plies carry a distinct rose/amber ring indicator so the player immediately sees *where* in the game the turning points happened.
- **Board & Right Rail**:
  - Board renders `fen_before` in non-destructive `previewState` with a clear `"KEY MOMENT 1 OF 3 — MOVE 14"` banner and accepts direct click/drag retry moves (including the shared `Q/R/B/N` promotion picker) routed to `POST /api/games/{id}/review/attempt` (never `/api/move`).
  - Right Rail shows the moment card with progress pills (`1 / 3`), retry feedback (with plain fallback badges when `fallback: true`), **Hint**, **Try in Plan Mode**, **Reveal Answer** + **Show me**, **Fork from here** (calling `POST /api/branch/fork` at `ply_index` so you can play out your new idea against Stockfish!), **Next Moment**, and **Exit Review** (`Esc`).
  - If the completed game is not the active session game, **Review Key Moments** first loads it via `POST /api/games/load`. Forking from review creates a sandbox fork on that game and never mutates the completed mainline or Elo.

## Risks / Trade-offs

- **[Older completed games missing `detail_json` on a ply]** → Reconstruct `fen_before` deterministically by replaying `'main'` `game_branches` moves up to `ply_index` via `corentings/chess/v3`, so review never breaks even if stored metric detail fields are minimal.
- **[Player retries inside Review accidentally calling `/api/move`]** → Review mode uses the exact same non-destructive `previewState` isolation pattern as Plan Mode, blocking `/api/move` while review is active and cleanly restoring the completed game on **Exit Review** (`Esc`).
