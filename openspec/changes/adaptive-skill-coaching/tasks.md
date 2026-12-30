# Tasks: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## 1. Deterministic Skill Estimator and Opponent Ladder

- [ ] 1.1 Implement `update_skill_estimate()` (Glicko-inspired update + capped ACPL/blunder/plan-hold anchor, triggered on completed checkmate/draw/resign games and ignoring unfinished/abandoned games), stretch-target calculation (`+50..+120` Elo with consecutive-loss easing), and `build_opponent_config(target_elo)` producing `OpponentEngine` configs across both the calibrated sub-1320 MultiPV ladder and `UCI_Elo` 1320–2400+. Verify with unit tests.
- [ ] 1.2 Implement deterministic mistake-motif classification (`hung_piece`, `check_into_capture`, `missed_capture`, `allowed_mate`, `hopeful_opponent_move`, `missed_defense`) and rolling Learner Focus Profile aggregation over `CoachStore` (`coaching_metrics`). Verify with unit tests.

## 2. Backend Adaptive Session and Socratic Context Injection

- [ ] 2.1 Integrate Adaptive mode into `ChessCoachSession` (supporting `level="adaptive"` alongside all manual levels, routing `build_opponent_config()` cleanly into `self.opponent_engine.play_move()`, running automatic post-game profile updates on checkmate/stalemate/draw/resign persisted to SQLite, enriching `GET /api/profile`, and adding `POST /api/profile/adaptive`). Verify with backend tests.
- [ ] 2.2 Inject the compact verified Learner Focus Profile into Plan Coaching, Socratic Hints, and Plan Chat prompts while preserving all output-verification and strict Socratic non-leakage checks. Verify with unit tests confirming zero best-move or destination-square leaks when focus context is present.

## 3. Play Tab Adaptive UI and Progress Summary

- [ ] 3.1 Add **Adaptive (Slightly Above You)** to the Play difficulty selector, render a compact Learner Level & Focus summary badge/panel (powered by `GET /api/profile`, working offline without an LLM), and display the post-game skill/target adjustment summary in the Play UI. Verify with frontend UI tests.

## 4. Documentation and Phase 10 Verification

- [ ] 4.1 Update project documentation to cover Adaptive Difficulty, the 600–2400+ `OpponentEngine` stretch ladder, and the persistent Learner Focus Profile.
- [ ] 4.2 Run the backend and frontend test suites and confirm all Phase 1–10 tests pass cleanly before stopping for user review.
