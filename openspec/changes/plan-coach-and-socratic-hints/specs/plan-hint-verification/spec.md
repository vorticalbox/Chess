# Spec Delta: plan-hint-verification

## Purpose

Provides a dedicated deterministic output verifier for multi-ply plan coaching and MultiPV-3 Socratic hints, catching factual hallucinations and answer leaks before text reaches the user, retrying once, and falling back with explicit labeling.

## ADDED Requirements

### Requirement: Grounded move, square, and capture checks for plan prose
The plan verifier MUST be implemented separately from single-move `verify_strategic_output()` and MUST verify that every move (SAN/UCI), board square, and piece/capture claim mentioned in plan coaching prose appears in the supplied verified plan facts or is true on the relevant board state in the plan.

#### Scenario: Hallucinated square or capture rejected
- **WHEN** the LLM claims a capture or piece on a square that does not exist in the plan facts or on any relevant plan board
- **THEN** the plan verifier rejects the output with a descriptive error naming the unverified claim

#### Scenario: Accurate piece-and-square reference accepted
- **WHEN** the LLM mentions `"their pawn on h3"` and `"knight on g4"` matching the verified `Ng4+` / `hxg4` plan facts
- **THEN** the plan verifier passes the output with zero errors

### Requirement: Progressive leak prevention for plan Nudge and Pointer
At `nudge` and `pointer` levels, the plan verifier MUST reject any response that mentions the better move (in SAN, UCI, or equivalent move phrasing).

#### Scenario: Better move leaked during Nudge or Pointer
- **WHEN** the LLM mentions the better move `Qxe5` during a `nudge` or `pointer` response for the `c6` test position
- **THEN** the plan verifier rejects the response as a progressive-disclosure leak

### Requirement: Strict zero-leakage verification for all three MultiPV hint moves
Because Socratic hints pass the top three Stockfish moves to the LLM, the hint verifier MUST reject any output that reveals ANY of the three moves in ANY form: SAN or UCI notation, destination square, naming the player's own piece to move (while still allowing references to the opponent's pieces), or descriptive move phrasing such as `"queen in front of your king"` or `"move your queen"`.

#### Scenario: Hint leaks destination square or player piece
- **WHEN** the LLM responds `"Think about moving your queen to e7."` or `"Your knight has a strong square on a5."` when `Qe7` or `Na5` is among the top 3 moves
- **THEN** the hint verifier rejects the response for leaking a candidate move's piece/destination

#### Scenario: Hint uses descriptive phrasing for a candidate move
- **WHEN** the LLM responds with descriptive move instructions such as `"put your queen in front of your king"` matching a top-3 candidate move
- **THEN** the hint verifier rejects the response as a descriptive move leak

#### Scenario: All five real-game test positions pass zero-leakage check
- **WHEN** Socratic hints (levels 1–3) are verified across all 5 real-game Black test positions from the specification
- **THEN** no accepted hint (LLM or template fallback) reveals any of the top 3 Stockfish moves in notation, destination square, player piece name, or descriptive phrasing

### Requirement: Single retry followed by labeled template fallback
Whenever plan or hint output fails verification, the backend MUST retry the LLM call at most once (supplying the verification errors to fix), and if the retry also fails, MUST return the deterministic Phase 2 plan template or threat-facts hint template with `fallback: true`, a populated `fallback_reason`, and a server warning log.

#### Scenario: First attempt fails, retry succeeds
- **WHEN** the first LLM attempt leaks a destination square and the single retry produces a clean non-leaking hint
- **THEN** the backend returns the verified retry text with `attempts: 2` and `fallback: false`

#### Scenario: Both attempts fail verification
- **WHEN** both the initial LLM call and the single retry fail verification
- **THEN** the backend logs both failure reasons, returns the deterministic template with `attempts: 2`, `fallback: true`, and `fallback_reason`, and the UI plainly marks it as a fallback
