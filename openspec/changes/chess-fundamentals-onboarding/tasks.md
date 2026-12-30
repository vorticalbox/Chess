# Tasks: Interactive Chess Fundamentals Lessons and Guided First Game

## 1. Curriculum Catalog and Deterministic Validator

- [ ] 1.1 Implement the 11 White-to-move fundamentals lessons (Pawn, Rook, Bishop, Queen, Knight, King, Castling, Promotion, En Passant with `setup_fen` + `setup_move_uci` intro move, Check's 3 escapes, Checkmate vs Stalemate), deterministic `corentings/chess/v3` move/goal validation, visual annotation highlight/arrow hints, and offline plain-English template feedback (plus optional `CoachLLM` phrasing with fallback visibility). Verify with `go test -race` curriculum unit tests asserting every exercise FEN parses cleanly as a valid position, is White-to-move, validates En Passant setup moves, and has at least one legal move passing its goal predicate.

## 2. Backend Routes and SQLite Progress Tracking

- [ ] 2.1 Add `GET /api/lessons`, `POST /api/lessons/start`, `POST /api/lessons/step`, and `POST /api/onboarding/skip` (accepting optional `starting_band`: `beginner`/`casual`/`club`/`strong`) in the Laravel Go backend, persisting lesson status and starting skill band in `CoachStore` (`lesson_progress` and `learner_profile`) without mutating live Play state. Verify with `go test -race` feature tests.

## 3. Learn UI, Onboarding Flow, and Guided First Game

- [ ] 3.1 Add the **Learn** tab and first-launch onboarding prompt (`Start Fundamentals` vs `I already know the rules — Play now` with optional starting skill band picker) to the React + TypeScript UI, reusing `<ChessBoard>`, shared pawn promotion picker, piece-glide animation (animating Black's 2-square pawn push on En Passant exercises), and annotation overlay hints, plus the one-click **Play Your First Game** transition into lowest-level Stockfish on the Play tab. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 9 Verification

- [ ] 4.1 Update project documentation with the Fundamentals Lessons & Guided First Game section.
- [ ] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, verifying all lessons work with no LLM running, before stopping for user review.
