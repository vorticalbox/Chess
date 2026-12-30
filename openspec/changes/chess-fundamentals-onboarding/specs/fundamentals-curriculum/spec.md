# Spec Delta: fundamentals-curriculum

## Purpose

Teaches beginners how chess pieces move, capture, and follow special rules through hands-on White-to-move `corentings/chess/v3`-validated board exercises with SQLite progress tracking, transitioning smoothly into a guided first game against lowest-strength Stockfish while allowing experienced players to skip and pick an initial skill band.

## ADDED Requirements

### Requirement: Complete White-to-move piece-movement and rules curriculum
The backend MUST provide an ordered 11-lesson White-to-move fundamentals curriculum covering all six piece types (Pawn, Rook, Bishop, Queen, Knight, King) plus essential rules (Castling, Pawn Promotion, En Passant, Check's three escapes — capture, block, king move — and Checkmate vs Stalemate). Every exercise MUST be defined by a valid FEN verified deterministically with `corentings/chess/v3`.

#### Scenario: Listing curriculum with persisted progress
- **WHEN** the client calls `GET /api/lessons`
- **THEN** the server returns the ordered list of 11 lessons with each lesson's title, goal summary, exercise count, and persisted completion status from SQLite

#### Scenario: All curriculum exercises are legal, White-to-move, and solvable
- **WHEN** automated tests load the full curriculum
- **THEN** every exercise FEN parses cleanly as a valid `corentings/chess/v3` position, is White-to-move, validates any En Passant `setup_fen` + `setup_move_uci` transition, and has at least one legal move satisfying its goal predicate

### Requirement: Interactive hands-on move validation, special-rule UX, and visual guidance
While practicing a lesson exercise, the player MUST make moves directly on the SVG board (using the shared promotion picker for Promotion exercises, and seeing Black's 2-square pawn push animated on En Passant exercises), with `POST /api/lessons/step` validating legality and goal completion via `corentings/chess/v3`, returning immediate deterministic feedback plus visual annotation highlights/arrows, and persisting completion to SQLite without touching any active Play game.

#### Scenario: Completing a knight or promotion exercise
- **WHEN** the player moves the knight to a valid target square (or promotes a pawn via the shared Q/R/B/N picker in the Promotion lesson)
- **THEN** `/api/lessons/step` marks the exercise solved, advances to the next exercise (or marks the lesson completed in SQLite), and returns encouraging feedback

#### Scenario: En Passant exercise animates prior two-square pawn advance
- **WHEN** the learner opens an En Passant exercise
- **THEN** the UI animates the opponent's 2-square pawn push from `setup_fen` into the exercise `fen` so the learner sees why the en passant capture is immediately legal

#### Scenario: Making a legal but off-goal move or requesting a hint
- **WHEN** the player plays a legal move that misses the exercise goal (or clicks lesson hint)
- **THEN** the backend explains why it missed the goal without mutating any live Play game, returns visual highlight/arrow hints, and lets the player retry

#### Scenario: Lessons work with no LLM running
- **WHEN** a learner completes exercises while no LLM provider is configured or reachable
- **THEN** every lesson instruction, hint, and completion message works cleanly using deterministic templates

### Requirement: First-launch onboarding choice, optional starting skill picker, and guided first game
When `onboarding_completed` is false in SQLite, the UI MUST offer a clear choice between starting Fundamentals or skipping directly to Play (with an optional starting skill band picker: `Beginner ~800`, `Casual ~1100`, `Club ~1450`, `Strong ~1800`). Completing fundamentals MUST smoothly start a guided first game against the lowest Stockfish strength.

#### Scenario: Beginner completes fundamentals and starts first game
- **WHEN** a learner finishes the fundamentals curriculum and clicks **Play Your First Game**
- **THEN** `onboarding_completed` is saved in SQLite and the Play tab launches a new game on the lowest Stockfish strength with a coach welcome introducing Plan mode, Hint, and Chat

#### Scenario: Experienced player skips lessons with a starting skill band
- **WHEN** an experienced player clicks **I already know the rules — Play now** and selects `Club (~1450)`
- **THEN** `POST /api/onboarding/skip` saves `onboarding_completed = 1` and seeds `estimated_elo = 1450` (with high placement `rating_rd`) in SQLite, opens Play immediately, and keeps **Learn** accessible in the tab bar anytime
