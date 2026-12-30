# Proposal: Interactive Chess Fundamentals Lessons and Guided First Game

## Why

A complete chess teacher should welcome absolute beginners as well as improving players: teaching how every piece moves and how special rules work right on the interactive board, then transitioning smoothly into a first real game against the lowest Stockfish level where Plan mode, Hints, and Socratic chat take over. Storing lesson progress in SQLite lets learners pause and resume anytime while letting experienced players skip straight to playing.

## What Changes

- Add a curated, `python-chess`-validated fundamentals curriculum (`src/lessons.py`) covering piece movement and captures (Pawn, Rook, Bishop, Queen, Knight, King) plus special rules and endings (Castling, En Passant, Pawn Promotion, Check & 3 Escapes, Checkmate vs Stalemate).
- Add lesson HTTP routes in `src/web_app.py` (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) persisted to SQLite `lesson_progress` and `learner_profile.onboarding_completed` via `CoachStore`.
- Add a lightweight **Learn** workspace view (or onboarding flow) in `src/web_ui.html` reusing the existing SVG board and visual annotation overlay (`highlight_squares`, `draw_arrows`) so beginners practice legal moves and mini-objectives hands-on with immediate deterministic feedback (and optional warm LLM coaching explanations, working completely offline with templates when no LLM is running).
- Add a seamless first-game transition: on first launch (when `onboarding_completed` is false), offer **Start Fundamentals** or **I already know the rules — Play now**, and on completing the curriculum (or skipping), launch a guided first game on the lowest Stockfish level with brief coach prompts introducing **Plan**, **Hint**, and **Chat**.

## Capabilities

### New Capabilities

- `fundamentals-curriculum`: Interactive `python-chess`-validated piece-movement and rules lessons with visual board highlights, persistent SQLite progress, skip/revisit support, and guided launch into a first game against lowest Stockfish.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/lessons.py` (curriculum definitions, deterministic step validator, template feedback, optional LLM phrasing), new routes in `src/web_app.py` backed by `src/storage.py` (`lesson_progress` and `learner_profile`).
- **Frontend**: `src/web_ui.html` onboarding prompt + **Learn** tab/panel reusing the existing SVG board and `#annotLayer` overlays, plus guided first-game handoff into the Play tab.
- **Tests**: New `src/test_lessons.py` (validating every lesson FEN, legal/illegal step handling, goal detection, persistence, and offline no-LLM operation), `src/test_web_app.py` endpoint tests, and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with the Fundamentals Lessons & Onboarding flow.
- **Out of Scope**: Video tutorials, gamified leaderboards/streaks, accounts, and UI restyling.
