# Spec Delta: adaptive-difficulty-engine

## Purpose

Deterministically estimates the learner's chess strength from verified Stockfish game and plan metrics in SQLite (updated cleanly on completed games including checkmate, draw, and resign) and dynamically configures `OpponentEngine` to play slightly above the learner's current level across the 600–2400+ range.

## ADDED Requirements

### Requirement: Deterministic learner skill estimation from verified metrics
The backend MUST compute and persist `estimated_elo` (bounded 600–2400) and uncertainty `rating_rd` in SQLite strictly from deterministic Stockfish and completed mainline game-result evidence (`checkmate`, `stalemate`, `draw`, `resign`): outcomes from the human's point of view against opponent target strength, capped per-game ACPL, blunder rate, and checked-plan hold rate, honoring any initial skill band seeded when skipping onboarding. Unfinished games, sandbox-fork completions, and reserved `abandoned` rows MUST NOT trigger win/loss Elo rating updates, and the LLM MUST NEVER invent or directly set the rating. `GET /api/profile` MUST include `rating_trend` from the last 20 completed-game `estimated_elo_after` values.

#### Scenario: Strong performance raises estimated level quickly during placement
- **WHEN** a new learner with high initial `rating_rd` wins two completed games against an 800-target opponent with low ACPL and few blunders
- **THEN** `estimated_elo` increases meaningfully, `rating_rd` decreases, and the updated profile is persisted to SQLite

#### Scenario: Resignation and drawn games update rating cleanly while unfinished games do not
- **WHEN** a learner resigns a game or completes a draw via `POST /api/resign` or `POST /api/draw`, versus starting a new game while an active game is unfinished
- **THEN** resigned and drawn games run `UpdateSkillEstimate()` with `S = 0.0` / `S = 0.5`, while unfinished games leave `estimated_elo` unchanged

#### Scenario: Stabilized rating resists single-game noise
- **WHEN** an established learner with low `rating_rd` plays one outlier game
- **THEN** `estimated_elo` shifts smoothly without erratic jumps

### Requirement: Dynamic OpponentEngine tuning slightly above the learner's level
When Adaptive Difficulty is enabled, the backend MUST configure `OpponentEngine` to target slightly above `estimated_elo` (`+50` to `+120` Elo, eased back toward `+0` to `+30` after consecutive decisive losses so games stay winnable with good thinking), using a calibrated sub-1320 beginner ladder (executed inside `OpponentEngine.PlayMove()`) below Stockfish's `UCI_Elo` floor and `UCI_LimitStrength`/`UCI_Elo` from 1320 upward.

#### Scenario: Beginner below Stockfish UCI_Elo floor gets a fair stretch opponent
- **WHEN** a learner's `estimated_elo` is `750` in Adaptive mode
- **THEN** `BuildOpponentConfig()` passes a calibrated low-strength config (low `Skill Level`, shallow depth, and MultiPV soft selection) to `OpponentEngine` targeting ~830 rather than Stockfish's ~1320 `UCI_Elo` floor

#### Scenario: Intermediate player above 1320 uses UCI_Elo stretch target
- **WHEN** a learner's `estimated_elo` is `1450` in Adaptive mode
- **THEN** `OpponentEngine` configures `UCI_LimitStrength=true` with `UCI_Elo` slightly above `1450` (e.g. `1530`)

#### Scenario: Consecutive heavy losses ease the stretch offset
- **WHEN** a learner loses two or more consecutive adaptive games decisively
- **THEN** the stretch offset narrows and `estimated_elo` adjusts downward so the next opponent remains challenging but achievable

### Requirement: Toggleable Adaptive mode with manual override and transparent feedback
The Play tab MUST offer **Adaptive** in the difficulty selector alongside all manual preset levels (`Beginner` through `Max`). Selecting a manual level MUST override adaptive targeting cleanly, and finishing an Adaptive game MUST display a plain-English summary of the updated level estimate and next opponent target.

#### Scenario: Manual override respected
- **WHEN** the player switches the difficulty selector from **Adaptive** to **Club (1450 Elo)**
- **THEN** the session uses the fixed Club configuration without dynamically overriding it until **Adaptive** is selected again

#### Scenario: Post-game adaptive summary displayed
- **WHEN** an Adaptive game concludes (checkmate, stalemate, draw, or resign)
- **THEN** the backend updates SQLite, computes the next target strength, and returns a post-game summary explaining the player's accuracy, updated level estimate, and next opponent target
