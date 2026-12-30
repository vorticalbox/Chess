# Tasks: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## 1. Deterministic Skill Estimator and Opponent Ladder

- [ ] 1.1 Implement `UpdateSkillEstimate()` (Glicko-inspired update + capped ACPL/blunder/plan-hold anchor, triggered on completed mainline checkmate/draw/resign games and ignoring unfinished games and sandbox-fork completions), stretch-target calculation (`+50..+120` Elo with consecutive-loss easing), and `BuildOpponentConfig(targetElo)` producing `OpponentEngine` configs across both the calibrated sub-1320 MultiPV ladder and `UCI_Elo` 1320–2400+. Verify with `go test -race` unit tests.
- [ ] 1.2 Implement deterministic mistake-motif classification (`hung_piece`, `check_into_capture`, `missed_capture`, `allowed_mate`, `hopeful_opponent_move`, `missed_defense`) and rolling Learner Focus Profile aggregation over `CoachStore` (`coaching_metrics`). Verify with `go test -race` unit tests.

## 2. Backend Adaptive Session and Socratic Context Injection

- [ ] 2.1 Integrate Adaptive mode into `ChessCoachSession` in Laravel Go (supporting `level="adaptive"` alongside all manual levels, routing `BuildOpponentConfig()` cleanly into `OpponentEngine.PlayMove()`, running automatic post-game profile updates on checkmate/stalemate/draw/resign persisted to SQLite, enriching `GET /api/profile`, and adding `POST /api/profile/adaptive`). Verify with `go test -race` feature tests.
- [ ] 2.2 Inject the compact verified Learner Focus Profile into Plan Coaching, Socratic Hints, and Plan Chat prompts while preserving all output-verification and strict Socratic non-leakage checks. Verify with `go test -race` unit tests confirming zero best-move or destination-square leaks when focus context is present.

## 3. Play Tab Adaptive UI and Progress Summary

- [ ] 3.1 Add **Adaptive (Slightly Above You)** to the React + TypeScript Play difficulty selector, render a compact Learner Level & Focus summary badge/panel (powered by `GET /api/profile`, working offline without an LLM), and display the post-game skill/target adjustment summary in the Play UI. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 10 Verification

- [ ] 4.1 Update project documentation to cover Adaptive Difficulty, the 600–2400+ `OpponentEngine` stretch ladder, and the persistent Learner Focus Profile.
- [ ] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm all Phase 0–10 checks pass cleanly before stopping for user review.
