# Design: Interactive Chess Fundamentals Lessons and Guided First Game

## Context

See `proposal.md` for motivation. This is Phase 9 of the greenfield chess teaching system. By Phase 9 we have:
- `src/engine.py` (`AnalysisEngine`, `OpponentEngine`, Phase 1)
- `src/llm.py` (multi-provider LLM + fallback visibility, Phase 2)
- `src/storage.py` (`CoachStore` with `lesson_progress` and `learner_profile`, Phase 3)
- Runnable Play app with SVG board, `animatePieceGlide`, and pawn promotion picker (`src/web_app.py` + `src/web_ui.html`, Phase 4)
- Plan mode, Socratic coaching, Chat, Move Tree, and `#annotLayer` visual overlays (Phases 5–8)

## Goals / Non-Goals

**Goals:**
- Keep every lesson exercise White-to-move for consistent beginner orientation and 100% deterministic in `python-chess`.
- Visually demonstrate special-rule context where it matters (e.g. animating Black's 2-square pawn advance on En Passant exercise load so the learner sees *why* en passant is legal right now).
- Keep lessons completely isolated from the active Play game (`session.board` is never mutated during lessons).
- Deliver immediate friendly feedback offline without an LLM, with optional warm `src/llm.py` elaboration when configured.
- Let experienced users skip fundamentals cleanly and pick an optional starting skill band (`Beginner ~800`, `Casual ~1100`, `Club ~1450`, `Strong ~1800`) seeded into `learner_profile.estimated_elo` with high placement `rating_rd`.

**Non-Goals:**
- Large tactical puzzle database or spaced-repetition decks.
- Audio effects or gamified streaks/leaderboards.

## Decisions

### 1. Declarative White-to-move lesson & exercise catalog (`src/lessons.py`)
- Define 11 compact, focused White-to-move lessons (2–3 quick interactive exercises each, ~25–30 total exercises):
  1. `pawn`: Pawn advances & diagonal captures
  2. `rook`: Ranks & files
  3. `bishop`: Diagonals & color complexes
  4. `queen`: Combined power
  5. `knight`: L-shape & jumping over pieces
  6. `king`: One-square steps & never stepping into check
  7. `castling`: Kingside & queenside castling for king safety
  8. `promotion`: Promoting a pawn on the 8th rank (using the shared Q/R/B/N promotion picker, including an underpromotion or avoiding-stalemate drill)
  9. `en-passant`: Capturing en passant immediately after a two-square advance — each exercise includes `setup_fen` + `setup_move_uci` (Black's 2-square pawn advance) so the frontend animates the enemy pawn moving two squares into the final `fen` with the en passant square active!
  10. `check`: Getting out of check — 3 explicit exercises covering all 3 escapes (capture the attacker, block the line, move the king)
  11. `checkmate-stalemate`: Delivering checkmate vs. avoiding stalemate
- **Goal types** (validated deterministically by `python-chess`):
  - `reach_square`: moved piece lands on one of `target_squares` (optionally `safe_only: true`).
  - `capture_square`: legal capture targeting `target_square` (or `is_en_passant: true`).
  - `castle`: `board.is_castling(move)`.
  - `promote`: `move.promotion is not None` (and `not board_after.is_stalemate()`).
  - `escape_check`: legal move matching category (`capture`, `block`, `king`) or any safe escape.
  - `checkmate`: `board_after.is_checkmate()`.
  - `avoid_stalemate`: legal move where `not board_after.is_stalemate()` and `board_after.is_checkmate()` (or retains a winning position).
- Every exercise exposes precomputed `hint_highlights` / `hint_arrows` (rendered via `#annotLayer`) and legal moves map (same shape as Play so the shared SVG board + promotion picker work seamlessly).

### 2. Onboarding skip with optional starting skill band
- `POST /api/onboarding/skip` accepts optional `{"starting_band": "beginner" | "casual" | "club" | "strong"}`:
  - Maps to initial `estimated_elo`: `beginner -> 800`, `casual -> 1100`, `club -> 1450`, `strong -> 1800` (defaulting to `800` if omitted), keeping `rating_rd = 300.0` so Phase 10's adaptive estimator still converges rapidly to the player's true strength.
  - Sets `onboarding_completed = 1` in SQLite (`learner_profile`).

### 3. Isolation from Play session state & guided first game
- Lesson endpoints (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) construct fresh `chess.Board(exercise.fen)` instances without touching `ChessCoachSession.board` or `session.history`.
- Clicking **Play Your First Game** calls `session.new_game(color="white", level="beginner")` (or `"adaptive"` once Phase 10 lands) and appends a concise persisted coach welcome message introducing **Plan**, **Hint**, and **Chat**.

## Risks / Trade-offs

- **[Invalid or unsolvable custom FENs]** → `python-chess` requires both kings for `board.is_valid()`. Every exercise FEN (and every En Passant `setup_fen` + `setup_move_uci` transition) MUST be verified in `src/test_lessons.py` (`board.is_valid()`, White to move, and >= 1 legal move passing the goal predicate).
- **[Onboarding prompt getting in the way of returning players]** → Displayed only when `learner_profile.onboarding_completed == 0`, permanently dismissed in SQLite on skip or completion while keeping **Learn** accessible in the tab bar anytime.
