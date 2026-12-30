# Spec Delta: adaptive-difficulty-engine

## Purpose

Deterministically estimates the learner's chess strength from verified Stockfish game and plan metrics in SQLite and dynamically configures Stockfish to play slightly above the learner's current level across the full 600–2400+ range.

## ADDED Requirements

### Requirement: Deterministic learner skill estimation from verified metrics
The backend MUST compute and persist `estimated_elo` (bounded 600–2400) and uncertainty `rating_rd` in SQLite strictly from deterministic Stockfish and game-result evidence: win/draw/loss outcomes against opponent target strength, per-game average centipawn loss (ACPL), blunder/mistake rate, and checked-plan hold rate. The LLM MUST NOT invent or directly set the rating.

#### Scenario: Strong performance raises estimated level quickly during placement
- **WHEN** a new learner with high initial `rating_rd` wins two games against an 800-target opponent with low ACPL and few blunders
- **THEN** `estimated_elo` increases meaningfully, `rating_rd` decreases, and the updated profile is persisted to SQLite

#### Scenario: Stabilized rating resists single-game noise
- **WHEN** an established learner with low `rating_rd` plays one outlier game
- **THEN** `estimated_elo` shifts smoothly without erratic jumps

### Requirement: Dynamic Stockfish tuning slightly above the learner's level
When Adaptive Difficulty is enabled, the backend MUST configure the opponent Stockfish engine to target slightly above `estimated_elo` (a stretch target of `+50` to `+120` Elo, eased back toward `+0` to `+50` after consecutive lopsided losses so games remain winnable with good thinking), using a calibrated sub-1320 beginner ladder below Stockfish's `UCI_Elo` floor and `UCI_LimitStrength`/`UCI_Elo` from 1320 upward.

#### Scenario: Beginner below Stockfish UCI_Elo floor gets a fair stretch opponent
- **WHEN** a learner's `estimated_elo` is `750` in Adaptive mode
- **THEN** the opponent engine uses a calibrated low-strength configuration (low `Skill Level`, shallow depth, and beginner-appropriate candidate selection) targeting ~825–870 rather than Stockfish's ~1320 `UCI_Elo` floor

#### Scenario: Intermediate player above 1320 uses UCI_Elo stretch target
- **WHEN** a learner's `estimated_elo` is `1450` in Adaptive mode
- **THEN** the opponent engine configures `UCI_LimitStrength=true` with `UCI_Elo` slightly above `1450` (e.g. `1525–1550`)

#### Scenario: Consecutive heavy losses ease the stretch offset
- **WHEN** a learner loses two or more consecutive adaptive games decisively
- **THEN** the stretch offset narrows and `estimated_elo` adjusts downward so the next opponent remains challenging but achievable

### Requirement: Toggleable Adaptive mode with manual override and transparent feedback
The Play tab MUST offer **Adaptive** in the difficulty selector alongside all existing manual levels (`Beginner` through `Max`). Selecting a manual level MUST override adaptive targeting cleanly, and finishing an Adaptive game MUST display a plain-English summary of the updated level estimate and next opponent target.

#### Scenario: Manual override respected
- **WHEN** the player switches `#levelSelect` from **Adaptive** to **Club (1350 Elo)**
- **THEN** the session uses the fixed Club configuration without dynamically overriding it until **Adaptive** is selected again

#### Scenario: Post-game adaptive summary displayed
- **WHEN** an Adaptive game concludes
- **THEN** the backend updates SQLite, computes the next target strength, and returns a post-game summary explaining the player's accuracy, updated level estimate, and next opponent target
