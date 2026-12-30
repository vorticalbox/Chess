# Spec Delta: plan-coaching

## Purpose

Turns verified Phase 5 plan-check facts into warm, concise, plain-English coaching delivered in three user-triggered progressive disclosure steps (Nudge, Pointer, Answer) without leaking the answer prematurely or inventing player motives.

## ADDED Requirements

### Requirement: Three-step progressive disclosure for plans
Plan coaching MUST expose three distinct levels — `nudge`, `pointer`, and `answer` — each triggered only by an explicit user click or request. At `nudge` level the coach highlights what is vulnerable or goes wrong in one short line; at `pointer` level it points to the piece or feature missed; at `answer` level it gives the full explanation and the better move.

#### Scenario: User steps from Nudge to Pointer to Answer
- **WHEN** a player's plan breaks on `Ng4+` (taken by the pawn on `h3`) and the player clicks **Nudge**, then **Pointer**, then **Answer**
- **THEN** **Nudge** flags the vulnerable knight on `g4`, **Pointer** directs attention to the pawn that just moved, and **Answer** explains the full refutation and the better move

#### Scenario: Better move withheld from prompt before Answer
- **WHEN** the backend constructs the LLM prompt for `nudge` or `pointer` level
- **THEN** the better move (SAN, UCI, and best-move continuation) MUST NOT appear anywhere in the prompt payload sent to the LLM

### Requirement: Structured four-part full explanation without invented motives
When a plan breaks and `answer` level is requested, the explanation MUST cover: (1) what the player was going for—using the player's note if supplied, and NEVER inventing a motive when no note was provided, (2) what goes wrong, (3) what the player missed, and (4) one concrete habit to take away.

#### Scenario: Player supplied an intention note
- **WHEN** the player submitted a note such as `"keep checking the king"` and requests **Answer**
- **THEN** the prompt supplies that note verbatim and the response references the player's stated goal while explaining what goes wrong, what was missed, and one takeaway habit

#### Scenario: Player left the note empty
- **WHEN** the player submitted no note and requests **Answer**
- **THEN** the prompt explicitly instructs the model that no motive was stated and MUST NOT invent an unstated motive

### Requirement: Warm plain-English tone and specific credit only
Plan coaching prose MUST be short, warm, direct plain English that refers to pieces with their squares (e.g., `"their pawn on h3"`) rather than bare notation alone, and MUST give credit only for something specific the player got right (such as sound opening plies before the break or a real tactical idea).

#### Scenario: Plan has sound early moves before breaking
- **WHEN** Black plans `Qxf1+, Kh2, Ng4+` where the first two moves are sound and `Ng4+` loses to `hxg4`
- **THEN** the coach can credit the sound first moves and describes `"their pawn on h3"` rather than bare notation alone

### Requirement: No-LLM template continuity
When no LLM server is running or the LLM fails verification after retry, every plan coaching step (`nudge`, `pointer`, `answer`) MUST still return a useful deterministic template derived from Phase 5 facts and MUST be labeled with `fallback: true` and `fallback_reason`.

#### Scenario: Nudge, Pointer, and Answer with LLM offline
- **WHEN** the player clicks **Nudge**, **Pointer**, or **Answer** while no LLM server is reachable
- **THEN** each step returns a level-appropriate deterministic template (withholding the better move at `nudge` and `pointer`) marked with `fallback: true`
