# Proposal: Interactive Chess Fundamentals Lessons and Guided First Game

## Why

A complete chess teacher should welcome absolute beginners as well as experienced players: teaching how every piece moves and how special rules work right on the interactive SVG board, then transitioning smoothly into a first real game against the lowest Stockfish level where Plan mode, Hints, and Socratic chat take over. Storing lesson progress in SQLite lets learners pause and resume anytime, while experienced players can skip straight to Play and optionally choose their starting skill band so adaptive difficulty calibrates right away.

## What Changes

- Create `src/lessons.py` with a curated, White-to-move, `python-chess`-validated 11-lesson fundamentals curriculum covering all six pieces (Pawn, Rook, Bishop, Queen, Knight, King) plus essential rules and endings (Castling, Pawn Promotion using the shared promotion picker, En Passant with an animated opponent 2-square pawn advance on exercise load, Check & 3 Escapes, Checkmate vs Stalemate).
- Add lesson and onboarding HTTP routes in `src/web_app.py` (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) persisted to SQLite (`lesson_progress` and `learner_profile`) via `CoachStore`.
- Support an optional `starting_band` (`beginner` ~800, `casual` ~1100, `club` ~1450, `strong` ~1800) on `POST /api/onboarding/skip` so experienced players who skip fundamentals don't have to grind placement games from 800 Elo.
- Add a lightweight **Learn** tab and first-launch onboarding prompt in `src/web_ui.html` reusing the existing SVG board, pawn promotion picker, `animatePieceGlide`, and `#annotLayer` overlays (`highlight_squares`, `draw_arrows`) with immediate deterministic feedback (plus optional warm `src/llm.py` phrasing, working completely offline with templates when no LLM is running).
- Add a seamless first-game transition: completing the curriculum (or clicking **Play Your First Game**) launches a guided game on the lowest Stockfish strength with a brief coach welcome introducing **Plan**, **Hint**, and **Chat**.

## Capabilities

### New Capabilities

- `fundamentals-curriculum`: Interactive White-to-move `python-chess`-validated piece-movement and rules lessons with visual board highlights, animated En Passant setup, shared promotion picker, persistent SQLite progress, skip + optional starting skill band picker, and guided launch into a first game against lowest Stockfish.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/lessons.py`, new routes in `src/web_app.py` backed by `src/storage.py` (`lesson_progress` and `learner_profile`).
- **Frontend**: `src/web_ui.html` onboarding prompt (with optional skill-band picker on skip) + **Learn** tab reusing the SVG board, promotion picker, `animatePieceGlide`, and `#annotLayer`, plus guided first-game handoff into Play.
- **Tests**: New `src/test_lessons.py` (validating every lesson FEN, legal/illegal step handling, goal detection, En Passant intro move validity, persistence, and offline no-LLM operation), `src/test_web_app.py`, and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with Fundamentals Lessons & Onboarding.
- **Out of Scope**: Video tutorials, gamified leaderboards/streaks, and multi-user accounts.
