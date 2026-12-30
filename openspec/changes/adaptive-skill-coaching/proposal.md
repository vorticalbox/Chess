# Proposal: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## Why

Playing against a fixed Stockfish difficulty quickly becomes either too easy (building bad habits) or overwhelmingly hard (discouraging learning). By estimating the player's real strength deterministically from verified Stockfish game and plan metrics stored in SQLite, automatically tuning Stockfish to play slightly above the player's current level, and feeding the player's recurring blind spots into the Socratic coach, the app continuously stretches the player's thinking just above their comfort zone.

## What Changes

- Add a deterministic skill-estimation and difficulty-calibration module (`src/adaptive.py`) backed by SQLite (`learner_profile` and `coaching_metrics` from `sqlite-persistence`):
  - Estimate the learner's current skill (`estimated_elo`, 600–2400) and uncertainty (`rating_rd`) from verified Stockfish data across games and checked plans: game outcomes vs opponent target Elo, average centipawn loss (ACPL), blunder/mistake rate, and plan-hold accuracy.
  - Dynamically select a Stockfish opponent target slightly above the learner's estimated level (`estimated_elo + stretch_offset`, e.g. `+50` to `+120` Elo), with a calibrated sub-1320 beginner ladder (handling Stockfish's ~1320 `UCI_Elo` floor smoothly from ~600 up through 2400+) and gentle automatic easing after consecutive lopsided defeats so games remain instructional rather than crushing.
- Add an **Adaptive (Slightly Above You)** difficulty mode in `src/web_app.py` and `src/web_ui.html` (default for new/onboarding learners, with manual Stockfish strength override always available) plus a post-game skill-update summary explaining how the target level adjusted and why.
- Aggregate recurring verified mistake categories from SQLite (`hung_piece`, `missed_capture`, `missed_defense`, `allowed_mate`, `hopeful_opponent_move`, etc.) into a compact **Learner Focus Profile** passed into Plan Coaching, Socratic Hints, and Plan Chat so the coach connects in-game moments to the habits that will push the player to the next level — while keeping every chess claim verified by Stockfish/`python-chess` and preserving Socratic non-spoiling rules.
- Expose learner progress, estimated rating trend, adaptive target, and current focus habits in the Play UI (`GET /api/profile`, `POST /api/profile/adaptive`).

## Capabilities

### New Capabilities

- `adaptive-difficulty-engine`: Deterministic SQLite-backed learner skill estimation, calibrated 600–2400+ Stockfish opponent ladder targeting slightly above the user's level, toggleable Adaptive mode with manual override, and post-game rating/target feedback.
- `personalized-teaching-focus`: Deterministic aggregation of recurring verified oversight motifs into a persistent Learner Focus Profile injected into Socratic coaching, Hints, and Chat to push the player's thinking higher.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/adaptive.py` (skill estimator, sub-1320 + `UCI_Elo` Stockfish configuration builder, blind-spot aggregator), integration in `src/web_app.py` (`Adaptive` opponent mode, post-game profile updates, `POST /api/profile/adaptive`), and learner-focus context injection in `src/plan_coach.py`, `src/socratic_hint.py`, and `src/plan_chat.py`.
- **Frontend**: `src/web_ui.html` Adaptive option in `#levelSelect`, compact Learner Level & Focus badge/popover in Play tab, and post-game level-adjustment card.
- **Tests**: New `src/test_adaptive.py` (rating convergence on synthetic game histories, sub-1320 Stockfish ladder legality/configuration, stretch-offset and loss-streak easing, blind-spot aggregation, and Socratic non-leakage with profile context), `src/test_web_app.py`, and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with Adaptive Difficulty and Learner Progress documentation.
- **Out of Scope**: Maia neural-net opponent, online Elo leaderboards, multi-user accounts, and fine-tuning.
