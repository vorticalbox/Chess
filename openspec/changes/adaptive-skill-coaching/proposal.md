# Proposal: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## Why

Playing against a fixed Stockfish difficulty quickly becomes either too easy (building bad habits) or overwhelmingly hard (discouraging learning). By estimating the player's real strength deterministically from verified Stockfish game and plan metrics stored in SQLite, automatically tuning `OpponentEngine` to play slightly above the player's current level, and feeding the player's recurring blind spots into the Socratic coach, the app continuously stretches the player's thinking just above their comfort zone.

## What Changes

- Create `src/adaptive.py` backed by SQLite (`learner_profile` and `coaching_metrics` from Phase 3):
  - Estimate the learner's current skill (`estimated_elo`, 600–2400) and uncertainty (`rating_rd`) deterministically whenever a game completes (`checkmate`, `stalemate`, `draw`, or `resign`; unfinished/abandoned games do not skew win/loss rating updates), combining outcome vs. opponent target Elo with verified accuracy evidence (capped ACPL, blunder rate, and plan-hold accuracy) and honoring any initial skill band selected during Phase 9 onboarding skip.
  - Dynamically select a Stockfish opponent target slightly above the learner's estimated level (`estimated_elo + stretch_offset`, `+50` to `+120` Elo), with a calibrated sub-1320 beginner ladder executed cleanly inside `OpponentEngine.play_move()` (handling Stockfish's ~1320 `UCI_Elo` floor smoothly from ~600 up through 2400+) and automatic stretch easing after consecutive decisive losses so games stay instructional.
- Add an **Adaptive (Slightly Above You)** difficulty mode in `src/web_app.py` and `src/web_ui.html` (default for new/onboarding learners, with manual Stockfish strength override always available) plus a post-game skill-update summary explaining how the target level adjusted and why.
- Aggregate recurring verified mistake categories from SQLite (`hung_piece`, `check_into_capture`, `missed_capture`, `missed_defense`, `allowed_mate`, `hopeful_opponent_move`) into a compact **Learner Focus Profile** passed into Plan Coaching (`src/plan_coach.py`), Socratic Hints (`src/socratic_hint.py`), and Plan Chat (`src/plan_chat.py`) so the coach connects in-game moments to the habits that will push the player to the next level — while keeping every chess claim verified and preserving strict Socratic non-spoiling rules.
- Expose learner progress, estimated rating trend, adaptive target, and current focus habits in the Play UI (`GET /api/profile`, `POST /api/profile/adaptive`).

## Capabilities

### New Capabilities

- `adaptive-difficulty-engine`: Deterministic SQLite-backed learner skill estimation (updated on completed/resigned/drawn games), calibrated 600–2400+ `OpponentEngine` stretch ladder, toggleable Adaptive mode with manual override, and post-game rating/target feedback.
- `personalized-teaching-focus`: Deterministic aggregation of recurring verified oversight motifs into a persistent Learner Focus Profile injected into Socratic coaching, Hints, and Chat without weakening non-spoiling verification.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/adaptive.py` (skill estimator, 600–2400+ `OpponentEngine` config builder, blind-spot aggregator), integration in `src/web_app.py` (`level="adaptive"`, post-game profile updates on checkmate/draw/resign, `GET /api/profile` enrichment, `POST /api/profile/adaptive`), and Learner Focus Profile injection in `src/plan_coach.py`, `src/socratic_hint.py`, and `src/plan_chat.py`.
- **Frontend**: `src/web_ui.html` **Adaptive** option in `#levelSelect`, compact Learner Level & Focus badge/popover in Play tab, and post-game level-adjustment card.
- **Tests**: New `src/test_adaptive.py` (rating convergence on synthetic game histories, Resign/Draw completion updates vs. unfinished-game exclusion, sub-1320/1320+ `OpponentEngine` configs, loss-streak easing, blind-spot aggregation, and Socratic non-leakage with profile context), `src/test_web_app.py`, and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with Adaptive Difficulty and Learner Progress documentation.
- **Out of Scope**: Maia neural-net opponent (cleanly pluggable via `OpponentEngine` later), online Elo leaderboards, multi-user accounts, and model fine-tuning.
