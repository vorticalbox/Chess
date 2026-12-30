# Spec Delta: plan-hint-verification

## Purpose

Provides dedicated deterministic output verifiers for multi-ply plan coaching and MultiPV-3 Socratic hints, catching factual hallucinations and answer leaks before text reaches the user, retrying once, and falling back with explicit labeling.

## ADDED Requirements

### Requirement: Grounded move, square, and capture checks for plan prose
`VerifyPlanOutput()` MUST verify that every move (SAN/UCI), board square, and piece/capture claim mentioned in plan coaching prose appears in the supplied verified plan facts or is true on the relevant board state in the plan.

#### Scenario: Hallucinated square or capture rejected
- **WHEN** the LLM claims a capture or piece on a square that does not exist in the plan facts or on any relevant plan board
- **THEN** `VerifyPlanOutput()` rejects the output with a descriptive error naming the unverified claim

#### Scenario: Accurate piece-and-square reference accepted
- **WHEN** the LLM mentions `"their pawn on h3"` and `"knight on g4"` matching the verified `Ng4+` / `hxg4` plan facts
- **THEN** `VerifyPlanOutput()` passes the output with zero errors

### Requirement: Progressive leak prevention for plan Nudge and Pointer
At `nudge` and `pointer` levels, `VerifyPlanOutput()` MUST reject any response that mentions the better move (in SAN, UCI, or equivalent move phrasing).

#### Scenario: Better move leaked during Nudge or Pointer
- **WHEN** the LLM mentions the better move `Qxe5` during a `nudge` or `pointer` response for the `c6` test position
- **THEN** `VerifyPlanOutput()` rejects the response as a progressive-disclosure leak

### Requirement: Strict zero-leakage verification for all three MultiPV hint moves
Because Socratic hints pass the top three Stockfish moves to the LLM, `VerifySocraticHint()` MUST reject any output that reveals ANY of the three moves in ANY form: SAN or UCI notation, ANY destination square of the top three moves anywhere in the text (even when occupied by an opponent piece), naming a player's specific piece type to move (while still allowing general non-piece safety questions and opponent piece mentions that do not name a top-3 destination square), or descriptive move phrasing such as `"queen in front of your king"` or `"move your queen"`.

#### Scenario: Hint leaks destination square even on an enemy-occupied square
- **WHEN** `Qxe5` is among the top 3 moves and the LLM responds `"Is their knight on e5 defended?"` or `"Think about moving your queen to e5."`
- **THEN** `VerifySocraticHint()` rejects the response because `e5` is a top-3 destination square

#### Scenario: Non-leaking square-less or opponent-piece question passes
- **WHEN** the LLM asks `"Is any of their pieces sitting undefended right now?"` or `"Think about what their queen and bishop are both pointing at."` without naming any top-3 move, destination square, or candidate player piece
- **THEN** `VerifySocraticHint()` accepts the response with zero errors

#### Scenario: Hint uses descriptive phrasing for a candidate move
- **WHEN** the LLM responds with descriptive move instructions such as `"put your queen in front of your king"` matching a top-3 candidate move
- **THEN** `VerifySocraticHint()` rejects the response as a descriptive move leak

#### Scenario: All five real-game test positions pass zero-leakage check
- **WHEN** Socratic hints (levels 1–3) are verified across all 5 real-game Black test positions
- **THEN** no accepted hint (LLM or template fallback) reveals any of the top 3 Stockfish moves in notation, destination square, player piece name, or descriptive phrasing. If a threat square is also a top-3 destination, the template uses square-less phrasing.

### Requirement: Single retry followed by labeled template fallback
Whenever plan or hint output fails verification, the backend MUST retry the LLM call at most once (supplying the verification errors to fix), and if the retry also fails, MUST return the deterministic Phase 5 plan template or threat-facts hint template with `fallback: true`, a populated `fallback_reason`, and a server warning log via `LogFallback()`.

#### Scenario: First attempt fails, retry succeeds
- **WHEN** the first LLM attempt leaks a destination square and the single retry produces a clean non-leaking hint
- **THEN** the backend returns the verified retry text with `attempts: 2` and `fallback: false`

#### Scenario: Both attempts fail verification
- **WHEN** both the initial LLM call and the single retry fail verification
- **THEN** the backend logs both failure reasons, returns the deterministic template with `attempts: 2`, `fallback: true`, and `fallback_reason`, and the UI plainly marks it as a fallback
