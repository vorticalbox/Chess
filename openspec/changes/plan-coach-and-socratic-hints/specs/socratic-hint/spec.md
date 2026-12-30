# Spec Delta: socratic-hint

## Purpose

Provides a standalone Play-tab Socratic Hint workflow backed by `AnalysisEngine` MultiPV-3 and deterministic opponent threat extraction (including check-safe null-move search) that guides the player's thinking without ever revealing the answer move.

## ADDED Requirements

### Requirement: MultiPV-3 and deterministic opponent threat extraction
When the player requests a Play-tab hint (with or without an active plan), the backend MUST compute Stockfish's top three legal moves (`AnalysisEngine.TopMoves(ctx, pos, 3, ...)` or fewer if fewer legal moves exist) with their scores and short lines, and MUST compute opponent threats deterministically in Go via `corentings/chess/v3`: what the opponent's last move attacks or opened up, which player pieces are attacked and undefended, and what the opponent would play if the player passed via `AnalysisEngine.NullMoveThreat()`.

#### Scenario: Null-move threat search when not in check
- **WHEN** the player is not in check and requests a hint
- **THEN** the backend evaluates a null-move board copy via `AnalysisEngine.NullMoveThreat()` to identify the opponent's concrete threat alongside last-move attacks/opened lines and undefended player pieces

#### Scenario: Null-move search skipped when in check
- **WHEN** the player's king is currently in check and requests a hint
- **THEN** `AnalysisEngine.NullMoveThreat()` returns `nil` safely and the hint extracts legal check/threat facts without passing an illegal position to Stockfish

### Requirement: Socratic hint prioritization and strict non-revealing phrasing
The hint response MUST be 1–2 sentences phrased as one thing to think about (typically a question): if the player faces immediate danger, the hint MUST address the threat first; otherwise, if the top three moves share an idea it hints at that idea, and if only the first move is good it hints at the problem it solves. It MUST NOT include any top-3 move, ANY top-3 destination square (even for an opponent-occupied square), or a specific candidate player piece to move; general safety questions and non-leaking opponent piece mentions are allowed.

#### Scenario: Player faces an immediate threat
- **WHEN** the opponent threatens mate, a heavy capture, or has an undefended player piece under attack
- **THEN** the hint focuses on the opponent's threat before suggesting any proactive plan, without naming any top-3 move, destination square, or candidate player piece

#### Scenario: Hint names opponent pieces safely
- **WHEN** the opponent's queen and bishop coordinate on a target
- **THEN** a hint such as `"Think about what their queen and bishop are both pointing at."` is accepted as valid

### Requirement: Three progressive narrowing hint levels plus separate answer reveal
Repeated clicks on the **Hint** button in the same live position MUST deliver up to three progressively narrower hints (`level` 1 = general threat/theme, `level` 2 = narrower area or idea, `level` 3 = narrowest remaining non-leaking cue) while still never revealing the answer. Revealing the answer MUST require clicking a separate **Show me the answer** button. **Hint** MUST use the live game FEN and MUST be disabled during Plan Mode.

#### Scenario: Pressing Hint three times narrows focus without spoiling
- **WHEN** the player clicks **Hint** three times in the same position
- **THEN** the UI requests levels 1, 2, and 3 in order, disables further narrowing after level 3, and none of the three hints reveal any of the top 3 moves

#### Scenario: Explicit Show me the answer reveal
- **WHEN** the player clicks **Show me the answer**
- **THEN** the backend returns the verified best move and explanation for that position and displays it in the coaching panel

#### Scenario: Position change resets hint level
- **WHEN** the player makes a move, undoes, loads a game, or starts a new game
- **THEN** the hint progression counter resets to level 0 for the new position

### Requirement: Threat-based template fallback when LLM is unavailable
If no LLM is running, or if the LLM hint fails verification after one retry, the backend MUST return a deterministic 1–2 sentence question built from the extracted threat facts, marked with `fallback: true`, and still passing `VerifySocraticHint()`.

#### Scenario: Hint button works with no LLM server
- **WHEN** the player clicks **Hint** while no LLM provider is configured or reachable
- **THEN** the Play tab displays a valid non-leaking threat/tactical question generated from deterministic templates and plainly labeled as a fallback
