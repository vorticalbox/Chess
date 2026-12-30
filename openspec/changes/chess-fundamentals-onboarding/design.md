# Design: Interactive Chess Fundamentals Lessons and Guided First Game

## Context

This is Phase 9 of the greenfield Go + Laravel Go chess teaching system. By Phase 9 we have:
- `AnalysisEngine` and `OpponentEngine` (Phase 1)
- Multi-provider `CoachLLM` adapter over `go.laravel.com/ai` + fallback visibility (Phase 2)
- `CoachStore` with `lesson_progress` and `learner_profile` (Phase 3)
- Runnable Laravel Go + Inertia/React/TypeScript Play app with SVG board, piece-glide animation, and pawn promotion picker (Phase 4)
- Plan mode, Socratic coaching, Chat, Move Tree, and the SVG annotation overlay (Phases 5–8)

## Goals / Non-Goals

**Goals:**
- Keep every lesson exercise White-to-move for consistent beginner orientation and 100% deterministic in Go (`corentings/chess/v3`).
- Visually demonstrate special-rule context where it matters (e.g. animating Black's 2-square pawn advance on En Passant exercise load so the learner sees *why* en passant is legal right now).
- Keep lessons completely isolated from the active Play game (the live session board is never mutated during lessons).
- Deliver immediate friendly feedback offline without an LLM, with optional warm LLM elaboration when configured.
- Let experienced users skip fundamentals cleanly and pick an optional starting skill band (`Beginner ~800`, `Casual ~1100`, `Club ~1450`, `Strong ~1800`) seeded into `learner_profile.estimated_elo` with high placement `rating_rd`.

**Non-Goals:**
- Large tactical puzzle database or spaced-repetition decks.
- Audio effects or gamified streaks/leaderboards.

## Decisions

### 1. Declarative White-to-move lesson & exercise catalog
- Define 11 compact, focused White-to-move lessons (2–3 quick interactive exercises each, ~25–30 total exercises):
  1. `pawn`: Pawn advances & diagonal captures
  2. `rook`: Ranks & files
  3. `bishop`: Diagonals & color complexes
  4. `queen`: Combined power
  5. `knight`: L-shape & jumping over pieces
  6. `king`: One-square steps & never stepping into check
  7. `castling`: Kingside & queenside castling for king safety
  8. `promotion`: Promoting a pawn on the 8th rank (using the shared Q/R/B/N promotion picker, including an underpromotion or avoiding-stalemate drill)
  9. `en-passant`: Capturing en passant immediately after a two-square advance — each exercise includes `setup_fen` + `setup_move_uci` (Black's 2-square pawn advance) so the frontend animates the enemy pawn moving two squares into the final `fen` with the en passant square active.
  10. `check`: Getting out of check — 3 explicit exercises covering all 3 escapes (capture the attacker, block the line, move the king)
  11. `checkmate-stalemate`: Delivering checkmate vs. avoiding stalemate
- **Goal types** (validated deterministically by `corentings/chess/v3`):
  - `reach_square`: moved piece lands on one of `target_squares` (optionally `safe_only: true`).
  - `capture_square`: legal capture targeting `target_square` (or en passant capture).
  - `castle`: legal kingside or queenside castling move.
  - `promote`: legal promotion move (and resulting position is not stalemate).
  - `escape_check`: legal move matching category (`capture`, `block`, `king`) or any safe escape.
  - `checkmate`: resulting position is checkmate.
  - `avoid_stalemate`: legal move where resulting position is not stalemate and delivers checkmate (or retains a winning position).
- Every exercise exposes precomputed `hint_highlights` / `hint_arrows` (rendered via the SVG annotation overlay) and legal moves map (same shape as Play so the shared SVG board + promotion picker work seamlessly).

### 2. Onboarding skip with optional starting skill band
- `POST /api/onboarding/skip` accepts optional `{"starting_band": "beginner" | "casual" | "club" | "strong"}`:
  - Maps to initial `estimated_elo`: `beginner -> 800`, `casual -> 1100`, `club -> 1450`, `strong -> 1800` (defaulting to `800` if omitted), keeping `rating_rd = 350.0` so Phase 10's adaptive estimator still converges rapidly to the player's true strength.
  - Sets `onboarding_completed = 1` in SQLite (`learner_profile`).

### 3. Isolation from Play session state & guided first game
- Lesson endpoints (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) construct fresh `corentings/chess/v3` positions from `exercise.FEN` without touching `ChessCoachSession`'s active board or move history.
- Clicking **Play Your First Game** calls `session.NewGame("white", "beginner")` (or `"adaptive"` once Phase 10 lands) and appends a concise persisted coach welcome message introducing **Plan**, **Hint**, and **Chat**.
- `POST /api/lessons/start` takes `{ lesson_id }` and resumes `detail_json.exercise_index` when the lesson is `in_progress`. `POST /api/lessons/step` takes `{ lesson_id, uci }` and persists the next `exercise_index`.

## Risks / Trade-offs

- **[Invalid or unsolvable custom FENs]** → `corentings/chess/v3` validates position legality and both kings. Every exercise FEN (and every En Passant `setup_fen` + `setup_move_uci` transition) MUST be verified by automated `go test` curriculum tests (valid position, White to move, and >= 1 legal move passing the goal predicate).
- **[Onboarding prompt getting in the way of returning players]** → Displayed only when `learner_profile.onboarding_completed == 0`, permanently dismissed in SQLite on skip or completion while keeping **Learn** accessible in the tab bar anytime.
