# Design: Interactive Chess Fundamentals Lessons and Guided First Game

## Context

See `proposal.md` for motivation. By Phase 6, the app already has:
- Multi-provider LLM support (Phase 1)
- Local SQLite persistence (`src/storage.py::CoachStore` with `lesson_progress` and `learner_profile.onboarding_completed`, Phase 2)
- Plan mode, Socratic coaching, and Chat (Phases 3–5)
- Playable Move Tree and SVG board annotation overlay (`#annotLayer` for `highlight_squares` and `draw_arrows`, Phase 6).

Reusing the existing SVG board and `#annotLayer` lets us deliver a crisp, hands-on chess fundamentals course with minimal new UI code and zero frameworks.

## Goals / Non-Goals

**Goals:**
- Make every lesson exercise 100% deterministic in `python-chess` (goals expressed as pure Python predicates: reach target square, capture target piece, escape check safely, deliver checkmate, perform castling/en passant/promotion).
- Keep lessons completely isolated from the active Play game (`session.board` is never touched during lessons).
- Deliver immediate, friendly feedback offline without an LLM, with optional warm LLM elaboration when a provider is configured.
- Provide a clean handoff into a first real game against the lowest Stockfish rung (`Beginner` / adaptive starter ~600–800).

**Non-Goals:**
- Full tactical puzzle database (Lichess puzzles, spaced repetition decks) — those can be a later change if desired.
- Restyling the app or adding audio/gamification badges.

## Decisions

### 1. Declarative lesson & exercise catalog (`src/lessons.py`)
- Define 11 compact, focused lessons (2–3 quick interactive exercises each, ~25–30 total exercises, completable in one sitting or across sessions):
  1. `pawn`: Pawn advances & diagonal captures
  2. `rook`: Ranks & files
  3. `bishop`: Diagonals & color complexes
  4. `queen`: Combined power
  5. `knight`: L-shape & jumping over pieces
  6. `king`: One-square steps & never stepping into check
  7. `castling`: Kingside & queenside castling for king safety
  8. `promotion`: Promoting a pawn on the 8th rank
  9. `en-passant`: Capturing en passant immediately after a two-square advance
  10. `check`: Getting out of check (capture, block, move king)
  11. `checkmate-stalemate`: Delivering checkmate vs avoiding stalemate
- **Goal types** (validated deterministically by `python-chess`):
  - `reach_square`: moved piece lands on one of `target_squares` (and optionally is not immediately captured if `safe_only: true`).
  - `capture_square`: legal capture targeting `target_square` (or `is_en_passant` for en passant).
  - `castle`: `board.is_castling(move)`.
  - `promote`: `move.promotion is not None` (optionally avoiding stalemate!).
  - `escape_check`: any legal move from a checked position matching a specific category (`capture`, `block`, `king`) or any safe escape.
  - `checkmate`: `board_after.is_checkmate()`.
  - `avoid_stalemate`: legal move where `not board_after.is_stalemate()` and `board_after.is_checkmate()` (or maintains winning position).
- Every exercise includes precomputed `hint_highlights` / `hint_arrows` (derived from `python-chess`, e.g. showing piece reach or target square) rendered via `#annotLayer`.

### 2. Isolation from Play session state
- Lesson endpoints (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) operate on stateless/lightweight exercise boards created fresh from the exercise FEN — never touching `ChessCoachSession.board` or `session.history`.
- Starting the guided first game calls `session.new_game(color="white", level="adaptive" or lowest beginner rung)` and appends a friendly introductory coaching welcome message explaining Plan mode, Hint, and Chat.

## Risks / Trade-offs

- **[Invalid or unsolvable custom FENs (e.g., missing enemy king)]** → `python-chess` requires both kings for `board.is_valid()` and legal-move generation. Every lesson FEN MUST include both White and Black kings placed out of the way (or participating in the drill) and be verified by `test_lessons.py` (`board.is_valid()` + at least one move passing the goal predicate).
- **[Onboarding banner annoying experienced users]** → Show the onboarding modal/card only when `learner_profile.onboarding_completed == 0`, with a single-click **"I already know the rules — Play now"** button that permanently dismisses it in SQLite while keeping **Learn** available in the tab bar.
