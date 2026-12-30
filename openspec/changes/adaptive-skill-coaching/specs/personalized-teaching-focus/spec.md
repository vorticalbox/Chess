# Spec Delta: personalized-teaching-focus

## Purpose

Aggregates verified Stockfish and `python-chess` mistake motifs from SQLite into a persistent Learner Focus Profile that guides the Socratic coach to target the player's recurring blind spots and push their thinking up a level.

## ADDED Requirements

### Requirement: Deterministic recurring blind-spot aggregation
The backend MUST classify and record verified mistake and plan-break motifs in SQLite (`hung_piece`, `missed_capture`, `missed_defense`, `allowed_mate`, `check_into_capture`, and `hopeful_opponent_move`) using `python-chess` and `AnalysisEngine` facts, and MUST aggregate recent history into a ranked Learner Focus Profile of top recurring blind spots and verified strengths.

#### Scenario: Recurring hanging-piece pattern surfaced
- **WHEN** a learner loses pieces to unguarded captures across several games and plans
- **THEN** `GET /api/profile` lists `"hanging pieces / undefended captures"` among the learner's top recurring focus habits with supporting verified counts from SQLite

#### Scenario: Improved habit recedes over time
- **WHEN** recent games and plans show far fewer instances of an earlier blind spot
- **THEN** the rolling window lowers that motif's priority and records the improvement as a strength

### Requirement: Level-aware Socratic coaching without breaking non-spoiling rules
Plan Coaching (`src/plan_coach.py`), Socratic Hints (`src/socratic_hint.py`), and Plan Chat (`src/plan_chat.py`) MUST receive the learner's compact verified Focus Profile (estimated level band, target stretch level, and top 2–3 recurring blind spots) so the coach tailors questions and takeaway habits to push the player's thinking higher, while NEVER violating board truthfulness or strict Socratic non-leakage rules (including the strict top-3 destination-square ban in Hints).

#### Scenario: Coach connects current mistake to a recurring habit
- **WHEN** a learner whose Focus Profile flags `"checking without checking defenders"` plays `Ng4+` into `hxg4` in Plan mode
- **THEN** the prompt includes that verified recurring habit so the coach's takeaway reinforces that specific thinking checklist without leaking the better move during Nudge/Pointer/Socratic chat

#### Scenario: Offline template mode still surfaces focus summary
- **WHEN** no LLM server is running and the player opens their Progress & Focus summary
- **THEN** the UI displays the player's SQLite estimated level, adaptive target, and verified recurring focus habits cleanly without requiring an LLM
