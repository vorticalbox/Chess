# Proposal: Interactive Chess Fundamentals Lessons and Guided First Game

## Why

A complete chess teacher should welcome absolute beginners as well as experienced players: teaching how every piece moves and how special rules work right on the interactive SVG board, then transitioning smoothly into a first real game against the lowest Stockfish level where Plan mode, Hints, and Socratic chat take over. Storing lesson progress in SQLite lets learners pause and resume anytime, while experienced players can skip straight to Play and optionally choose their starting skill band so adaptive difficulty calibrates right away.

## What Changes

- Implement a curated, White-to-move, `corentings/chess/v3`-validated 11-lesson fundamentals curriculum covering all six pieces (Pawn, Rook, Bishop, Queen, Knight, King) plus essential rules and endings (Castling, Pawn Promotion using the shared promotion picker, En Passant with an animated opponent 2-square pawn advance on exercise load, Check & 3 Escapes, Checkmate vs Stalemate).
- Add lesson and onboarding HTTP routes (`GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, `POST /api/onboarding/skip`) persisted to SQLite (`lesson_progress` and `learner_profile`) via `CoachStore`.
- Support an optional `starting_band` (`beginner` ~800, `casual` ~1100, `club` ~1450, `strong` ~1800) on `POST /api/onboarding/skip` so experienced players who skip fundamentals don't have to grind placement games from 800 Elo.
- Add a lightweight **Learn** tab and first-launch onboarding prompt in the web UI reusing the existing SVG board, pawn promotion picker, piece-glide animation, and SVG annotation overlay (`highlight_squares`, `draw_arrows`) with immediate deterministic feedback (plus optional warm LLM phrasing, working completely offline with templates when no LLM is running).
- Add a seamless first-game transition: completing the curriculum (or clicking **Play Your First Game**) launches a guided game on the lowest Stockfish strength (`beginner`, or `adaptive` once Phase 10 lands) with a brief coach welcome introducing **Plan**, **Hint**, and **Chat**.

## Capabilities

### New Capabilities

- `fundamentals-curriculum`: Interactive White-to-move `corentings/chess/v3`-validated piece-movement and rules lessons with visual board highlights, animated En Passant setup, shared promotion picker, persistent SQLite progress, skip + optional starting skill band picker, and guided launch into a first game against lowest Stockfish.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New fundamentals curriculum component and lesson/onboarding HTTP routes backed by `CoachStore` (`lesson_progress` and `learner_profile`).
- **Frontend**: Onboarding prompt (with optional skill-band picker on skip) + **Learn** tab reusing the SVG board, promotion picker, piece-glide animation, and annotation overlay, plus guided first-game handoff into Play.
- **Tests**: Curriculum unit tests (validating every lesson FEN, legal/illegal step handling, goal detection, En Passant intro move validity, persistence, and offline no-LLM operation), endpoint tests, and frontend UI tests.
- **Docs**: Fundamentals Lessons & Onboarding documentation.
- **Out of Scope**: Video tutorials, gamified leaderboards/streaks, and multi-user accounts.
