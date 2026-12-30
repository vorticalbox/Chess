# Spec Delta: plan-checker

## Purpose

Deterministically evaluates a player's hypothetical 1–8 ply move sequence against `AnalysisEngine` and `corentings/chess/v3` on a board copy, returning structured per-ply verdicts, refutation facts, break-point detection, and LLM-free plain-English templates.

## ADDED Requirements

### Requirement: Plan check HTTP endpoint and input validation
The backend MUST expose `POST /api/plan/check` accepting `generation`, `moves` (ordered list of 1 to 8 UCI strings), and an optional `note` string, plus `POST /api/plan/legal` returning legal moves (with promotion metadata and `is_game_over`) for stepped planning boards. A successful check MUST return an in-memory `plan_id`. The first plan ply MUST be the human's move, including when the human is Black. It MUST reject a stale `generation`, an empty move list, any illegal move, a plan exceeding 8 plies, or a request when it is not the human's turn, with an HTTP 400 JSON error containing a clear message, without mutating the live game state.

#### Scenario: Stale generation rejected
- **WHEN** a client posts to `/api/plan/check` with a `generation` that does not match the active session generation
- **THEN** the server responds with HTTP 400 and a clear stale-generation error, leaving the live board unchanged

#### Scenario: Illegal move or excessive length rejected
- **WHEN** a client posts an empty move list, an illegal UCI move, or more than 8 plies
- **THEN** the server responds with HTTP 400 naming the validation error

#### Scenario: One-ply plan and live-game invariance
- **WHEN** a valid 1-ply (or multi-ply up to 8 plies) plan is checked via `/api/plan/check`
- **THEN** the checker evaluates it cleanly, records a `plan_check` metric in `CoachStore`, and leaves the live board FEN, move history, session generation, and `OpponentEngine` completely unchanged

### Requirement: Engine abstraction and board isolation
Plan checking MUST operate exclusively on a copy of the session board (preserving prior move stack for last-moved-piece detection) and MUST perform all engine queries through `AnalysisEngine` (`TopMoves`, `EvaluateMove`) and the shared `ClassifyMove` / `LineFrames` helpers.

#### Scenario: Board copy preserves last-move context
- **WHEN** the plan checker analyzes a plan starting from a position where the opponent just moved a piece
- **THEN** the board copy preserves that last move while never pushing or popping moves on the real session board

### Requirement: User move evaluation and punishing-piece facts
For each of the player's moves in the plan, the checker MUST return its grade, centipawn loss against the best move, and—whenever the move loses meaningful value—the refuting reply, follow-up engine line, net material change, and `corentings/chess/v3` facts naming the punishing piece, its origin square, and whether it was the last piece to move.

#### Scenario: User move hangs a piece to a recently moved pawn
- **WHEN** Black plans `Qxf1+, Kh2, Ng4+` from `r3r1k1/ppQ2ppp/5n2/3P4/8/2Pb3P/P2B1PP1/q4NK1 b - - 0 19`
- **THEN** `Qxf1+` and `Kh2` are accepted as sound, `Ng4+` is flagged as losing to `hxg4` with net material loss of a knight, and `corentings/chess/v3` facts identify the punishing pawn on `h3` (and report `was_last_to_move` when move history shows `h2h3`)

#### Scenario: User move allows a forcing tactic
- **WHEN** Black plans `f6, d3, g6` from `rnbqkbnr/pppp1ppp/8/4p3/2B1P3/8/PPPP1PPP/RNBQK1NR b KQkq - 1 2` (the position after `1.e4 e5 2.Bc4`)
- **THEN** the checker flags the plan breaking on `f6` with White's `Qh5+` refutation, follow-up line, and queen-on-`d1` punishing-piece facts

#### Scenario: User misses a free capture while playing a defensive move
- **WHEN** Black plans `c6, Qxc6, bxc6` from `r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11`
- **THEN** the checker identifies that `c6` loses significant value relative to the best move `Qxe5` (capturing the knight on `e5`)

### Requirement: Predicted opponent move classification
For each opponent move predicted in the plan, the checker MUST classify it as `forced`, `best`, `reasonable`, or `mistake` (a hopeful blunder), and whenever it is not the best reply, MUST return the opponent's best reply and an assessment (`plan_vs_best`) of how the player's plan holds up against that best reply.

#### Scenario: Opponent has a stronger intermediate check
- **WHEN** Black plans `Na5, Qa4, Nxc4` from `r1bqk1nr/pppp1ppp/2nb4/4p3/2B1P3/1QP2N2/P2P1PPP/RNB1K2R b KQkq - 2 6`
- **THEN** predicted opponent move `Qa4` is classified as not the best reply, and the checker identifies `Bxf7+` as White's stronger reply and marks the plan broken (`break_kind: "hopeful_opponent_move"`)

#### Scenario: Opponent had better tries but the player's move still holds
- **WHEN** Black plans `Bd3, Qxb7, Qxf1#` from `r3r1k1/ppQ2ppp/5n2/3P1b2/8/2P5/P2B1PPP/q4NK1 b - - 0 18`
- **THEN** if Stockfish confirms `Bd3` stays sound against White's best reply, the checker marks `Bd3` sound (`holds: true`, `opponent_had_better: true`), classifies `Qxb7` as a mistake the player is hoping for (naming White's better replies), and notes that against `Qxb7` the follow-up `Qxf1#` mates

### Requirement: First break point and non-nitpicky plan verdict
The checker MUST return the first ply where the plan meaningfully breaks (either a losing player move or an opponent move that is an unrealistic mistake whose best reply refutes the player's plan), or report that the plan holds. A sound move that works without being Stockfish's top choice MUST be treated as holding rather than flagged as a break.

#### Scenario: Practical sound move is not nitpicked
- **WHEN** every player move in the plan keeps an acceptable evaluation (below the break threshold) and no predicted opponent reply relies on a refutable mistake
- **THEN** the checker reports `holds: true` and `break_ply: null` even if a move was `good` or `excellent` rather than Stockfish's `#1` choice

### Requirement: Deterministic template verdicts without an LLM
The checker MUST return a move-by-move list of plain-English template verdicts and an overall summary built solely from the verified engine and `corentings/chess/v3` facts so Plan mode works with no LLM server running.

#### Scenario: No LLM configured or running
- **WHEN** `/api/plan/check` is called while no LLM server is reachable
- **THEN** the endpoint succeeds with complete move-by-move verdicts, refutation replay frames, and template text without attempting any LLM network request
