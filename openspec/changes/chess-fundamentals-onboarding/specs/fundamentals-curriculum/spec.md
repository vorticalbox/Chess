# Spec Delta: fundamentals-curriculum

## Purpose

Teaches beginners how chess pieces move, capture, and follow special rules through hands-on `python-chess`-validated board exercises with SQLite progress tracking, transitioning smoothly into a guided first game against lowest-strength Stockfish.

## ADDED Requirements

### Requirement: Complete piece-movement and rules curriculum
The backend MUST provide an ordered fundamentals curriculum covering all six piece types (Pawn, Rook, Bishop, Queen, Knight, King) plus essential rules (Castling, En Passant, Pawn Promotion, Check escapes, and Checkmate vs Stalemate). Every lesson exercise MUST be defined by a valid FEN and verified deterministically with `python-chess`.

#### Scenario: Listing curriculum with persisted progress
- **WHEN** the client calls `GET /api/lessons`
- **THEN** the server returns the ordered list of lessons with each lesson's title, goal summary, exercise count, and persisted completion status from SQLite

#### Scenario: All curriculum exercises are legal and solvable
- **WHEN** automated tests load the full curriculum
- **THEN** every exercise FEN is legal under `python-chess` and has at least one legal move satisfying its completion goal

### Requirement: Interactive hands-on move validation and visual guidance
While practicing a lesson exercise, the player MUST make moves directly on the SVG board, with `POST /api/lessons/step` validating legality and goal completion via `python-chess`, returning immediate deterministic feedback plus visual board highlights/arrows when helpful, and persisting completion to SQLite.

#### Scenario: Completing a knight-movement exercise
- **WHEN** the player moves the knight to a valid target square in the Knight lesson
- **THEN** `/api/lessons/step` marks the exercise solved, advances to the next exercise (or marks the lesson completed in SQLite), and returns encouraging feedback

#### Scenario: Making a legal but off-goal move or requesting help
- **WHEN** the player plays a legal move that does not solve the exercise (or clicks a lesson hint)
- **THEN** the backend explains why it missed the goal without mutating any live Play game, highlights relevant squares/arrows, and lets the player retry

#### Scenario: Lessons work with no LLM running
- **WHEN** a learner completes exercises while no LLM provider is configured or reachable
- **THEN** every lesson instruction, hint, and completion message works cleanly using deterministic templates

### Requirement: First-launch onboarding choice and guided first game
When `onboarding_completed` is false in SQLite, the UI MUST offer a clear choice between starting the Fundamentals lessons or skipping directly to Play (marking onboarding complete while keeping lessons accessible anytime). Completing the fundamentals (or choosing to play) MUST smoothly start a guided first game against the lowest Stockfish difficulty level.

#### Scenario: Beginner completes fundamentals and starts first game
- **WHEN** a learner finishes the fundamentals curriculum and clicks **Play Your First Game**
- **THEN** `onboarding_completed` is saved in SQLite and the Play tab launches a new game on the lowest Stockfish strength with a brief coach welcome introducing Plan mode, Hint, and Chat

#### Scenario: Experienced player skips lessons
- **WHEN** a returning or experienced player clicks **I already know the rules — Play now**
- **THEN** `POST /api/onboarding/skip` sets `onboarding_completed = 1` in SQLite, opens the Play tab immediately, and keeps the **Learn** lessons accessible anytime
