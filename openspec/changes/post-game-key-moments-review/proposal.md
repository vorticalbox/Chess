# Proposal: Post-Game "Key Moments" Socratic Review

## Why

Live per-move feedback tells a player what happened in the moment, and Phase 10's post-game summary reports accuracy and rating adjustments — but real improvement comes from stepping back after a game ends and *retrying* the 2–3 critical turning points yourself without Stockfish immediately giving away the answer. Adding a guided **Post-Game Key Moments Review** turns every completed game into an interactive Socratic drill reusing our existing `coaching_metrics`, `AnalysisEngine`, `CheckPlan`, Socratic Hint verifier, and Top-Move-Strip Fork workflow.

## What Changes

- Add a deterministic Go `KeyMomentsSelector` built on `CoachStore` (`games`, `game_branches`, `coaching_metrics`) and `corentings/chess/v3`:
  - Selects up to **3 turning points** from any completed mainline game (`checkmate`, `stalemate`, `draw`, `resign`) by ranking human `blunder` and `mistake` plies by `loss_cp` and decisive mate swings, excluding garbage-time moves (`|eval_before| > 800 cp`), and preferring spaced moments rather than clustering back-to-back plies when alternatives exist.
  - Handles clean games gracefully (returning 0 moments + a crisp `"Clean game — no major turning points"` summary when no mistakes/blunders occurred).
- Add Laravel Go review routes:
  - `GET /api/games/{id}/review`: returns the ordered 0–3 key moments (`ply_index`, `fen_before`, `played_san`, `played_uci`, `grade_code`, `loss_cp`, `motif`, `legal_moves` for retrying on the board, and a non-spoiling prompt) — physically withholding `best_san`/`best_uci`/`best_pv` until the player retries or explicitly clicks **Reveal Answer**.
  - `POST /api/games/{id}/review/attempt`: evaluates the player's retry move (or optional 1–8 ply retry plan via `CheckPlan`) on a cloned board copy of `fen_before` using `AnalysisEngine`, classifying whether the retry finds a sound improvement (below break threshold, not nitpicking practical non-#1 moves), returns grounded coaching feedback (with single retry + labeled deterministic fallback via `CoachLLM` / `LogFallback`), and allows invoking Phase 6's strict Socratic **Hint**, explicit **Reveal Answer** (with **Show me** replay frames), or **Fork from here** (`POST /api/branch/fork`) to play the new line out against Stockfish.
  - Strictly preserves the completed game's mainline move history and NEVER re-triggers or mutates adaptive Elo rating updates.
- Add the **Review Key Moments** workflow into the React + TypeScript Play workspace (`openspec/ui-design.md`):
  - One-click **Review Key Moments** button on the post-game summary card and on completed games in Saved Games.
  - Marks the 2–3 key-moment plies distinctly on the horizontal Top Move Strip and steps cleanly `Moment 1 of 3 → Moment 2 of 3 → Moment 3 of 3` on `<ChessBoard previewState>`, supporting direct board retry moves (including the shared `Q/R/B/N` promotion picker), Plan Mode retry, Socratic **Hint**, **Reveal Answer**, **Show me** replay, and **Fork from here**.
- Add `go test -race` backend tests and Vitest/React frontend tests verifying zero best-move leakage prior to reveal, clean-game handling, Elo/mainline immutability, and offline no-LLM template continuity.

## Capabilities

### New Capabilities

- `post-game-review`: Deterministic 2–3 turning-point selector (`GET /api/games/{id}/review`), Socratic retry evaluation (`POST /api/games/{id}/review/attempt`), and interactive React Key Moments walkthrough reusing Top Move Strip previews, Hints, Plan Mode, and Forking without altering completed game results or Elo.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: Go `KeyMomentsSelector` and `PostGameReviewService`, Laravel Go routes `GET /api/games/{id}/review` and `POST /api/games/{id}/review/attempt`.
- **Frontend**: React + TypeScript **Review Key Moments** banner/stepper in the Coach & Chat Rail, key-moment markers on the Top Move Strip, direct board retry + Hint / Reveal / Fork controls, and entry triggers from post-game summary & Saved Games.
- **Tests**: `go test -race` selection, retry evaluation, non-leakage, and Elo-immutability tests + Vitest/React UI tests.
- **Docs**: Document Post-Game Key Moments Review in project documentation.
- **Out of Scope**: External FEN/PGN game import, cloud game databases, and automatic full-game re-analysis of every quiet ply.
