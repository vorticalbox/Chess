# Design: Chess Engine Abstraction Layer

## Context

This is Phase 1 of the greenfield Go + Laravel Go chess teaching system. Every downstream feature depends on concurrency-safe full-strength analysis (for move grading, multi-ply plan checking, MultiPV-3 hints, and null-move threat detection), deterministic board inspection over `github.com/corentings/chess/v3`, and an isolated strength-limited opponent engine (for static levels and adaptive 600–2400+ tuning).

## Goals / Non-Goals

**Goals:**
- Provide small, idiomatic Go interfaces (`AnalysisEngine`, `OpponentEngine`) with `context.Context` support and zero race conditions (`go test -race`).
- Guarantee position immutability: every engine method operates on a copy of the caller's chess position.
- Centralize Stockfish UCI stdio management (MultiPV, `cp`/`mate` bounds, `Skill Level`, `UCI_LimitStrength`, `UCI_Elo`, `nodes`, `depth`, `movetime`), score packing, `ClassifyMove`, `Levels`, `LineFrames`, and square attacker/defender helpers so all phases share one consistent contract.
- Support both named presets and custom adaptive configs (including sub-1320 MultiPV soft selection) directly inside `StockfishOpponentEngine`.
- Supply clean, chess-rule-validated `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles.

**Non-Goals:**
- Implementing Maia or other alternative engines in Phase 1 (only ensuring `OpponentEngine` makes them easy to plug in later).

## Decisions

### 1. Split `AnalysisEngine` and `OpponentEngine` Go interfaces
- **Decision**: Define two focused Go interfaces:
  - `AnalysisEngine`:
    - `Name() string`
    - `TopMoves(ctx context.Context, pos *chess.Position, k int, nodes int) ([]EngineLine, error)`
    - `EvaluateMove(ctx context.Context, pos *chess.Position, move *chess.Move, nodes int) (EngineLine, error)`
    - `EvaluateBoard(ctx context.Context, pos *chess.Position, nodes int) (BoardEval, error)` (White-POV packed score `{Mate}` or `{CP}` plus terminal status if game over)
    - `NullMoveThreat(ctx context.Context, pos *chess.Position, nodes int) (*EngineLine, error)` (returns `nil, nil` if side to move is in check or flipped FEN is invalid)
    - `Close() error`
  - `OpponentEngine`:
    - `Configure(ctx context.Context, cfg OpponentConfig) error`
    - `PlayMove(ctx context.Context, pos *chess.Position, cfg *OpponentConfig) (OpponentMoveResult, error)` (`Move *chess.Move`, `ScoreWhite *PackedScore`)
    - `Close() error`
- **Alternative considered**: One combined engine struct holding both Stockfish processes. Rejected because coaching analysis (always full strength) and opponent play (strength-limited, potentially swappable to Maia or a custom beginner sampler) have independent mutexes, lifecycles, and substitution needs.

### 2. Dedicated lightweight Stockfish UCI client + normalized structs
- Drive Stockfish directly over `os/exec` stdin/stdout with a clean, ~150-line UCI client that supports `setoption`, `isready`, `position fen ...`, `go nodes|depth|movetime [searchmoves ...]`, MultiPV `info` parsing (`depth`, `nodes`, `score cp|mate`, `lowerbound|upperbound`, `pv`), and `bestmove`, cleanly honoring `ctx.Done()` (`stop`).
- Each `EngineLine` returned by `TopMoves` and `EvaluateMove` contains:
  - `Score` (side-to-move `PackedScore`: `CP *int` or `Mate *int`), `ScoreWhite` (White-POV `PackedScore`)
  - `Depth`, `Nodes`, `Bound` (`"exact" | "lower" | "upper"`)
  - `PV` (UCI move strings), `SAN` (SAN move strings generated on a position copy)
- `ClassifyMove(bestScore, playedScore, sameMove)` computes `LossCP` (clamped `>= 0`), detects missed/allowed mate swings, and returns `MoveGrade{Code, Label, LossCP}`:
  - `sameMove` or `LossCP == 0` -> `best`
  - `LossCP < 20` -> `excellent`
  - `LossCP < 55` -> `good`
  - `LossCP < 110` -> `inaccuracy`
  - `LossCP < 220` -> `mistake`
  - `LossCP >= 220` (or allowed/missed decisive mate) -> `blunder`
- `LineFrames(pos, uciMoves)` steps a copy of `pos` through legal UCI moves and returns `[]ReplayFrame` (`{UCI, SAN, From, To, FEN, CheckSquare}`) so the React UI never implements chess rules.
- Deterministic board-fact helpers over `corentings/chess/v3`: square attackers/defenders by color (for pawns, knights, sliding pieces, kings), hanging-piece detection, last-move newly attacked squares, and king-count / FEN legality validation (`ValidatePosition`).

### 3. Internal locking and custom opponent configs
- `StockfishAnalysisEngine` and `StockfishOpponentEngine` each own an internal `sync.Mutex`.
- `Levels` defines named presets with canonical target Elo used by Play, onboarding, and Adaptive mode:
  - `beginner` → `800`: `Skill Level 0`, `depth 1`, `MultiPV 4`, `SoftPick true`
  - `casual` → `1100`: `Skill Level 3`, `depth 5`
  - `club` → `1450`: `UCI_LimitStrength true`, `UCI_Elo 1450`
  - `intermediate` → `1650`: `UCI_LimitStrength true`, `UCI_Elo 1650`
  - `advanced` → `1900`: `UCI_LimitStrength true`, `UCI_Elo 1900`
  - `master` → `2200`: `UCI_LimitStrength true`, `UCI_Elo 2200`
  - `max` → full strength: `Skill Level 20`, `nodes 250000`
  - Presets below Stockfish's ~1320 `UCI_Elo` floor use `Skill Level` + `depth`; presets at or above 1320 use `UCI_LimitStrength` + `UCI_Elo`.
- `StockfishOpponentEngine.PlayMove` also supports custom adaptive configs containing `MultiPV` and `SoftPick` / `TemperatureCP` (used by Phase 10's 600–950 beginner ladder to sample among reasonable non-mate-in-1 candidates cleanly without leaking UCI logic into handlers).

### 4. Cross-platform binary discovery & automatic crash/hang recovery
- `FindStockfish(explicit string)`:
  1. `explicit` argument or `STOCKFISH` env var
  2. Local engines directory under the project root (checking Windows `.exe` and macOS/Linux executable binaries)
  3. `exec.LookPath("stockfish")`
  - Return a clear error explaining how to install Stockfish or set `STOCKFISH`.
- **Automatic subprocess recovery (`StockfishAnalysisEngine` & `StockfishOpponentEngine`)**:
  - Every UCI call enforces a bounded `context.Context` deadline (default per-call guard timeout when the caller passes a deadline-less context) and sends `stop` on cancellation.
  - If the underlying Stockfish subprocess exits unexpectedly (EOF / broken pipe) or fails to respond to `stop`/`isready` within a short kill timeout (`500ms`), the wrapper terminates the dead/wedged child process cleanly, logs a structured `log/slog` warning, respawns a fresh Stockfish subprocess with full UCI handshake, **re-applies the last configured `OpponentConfig`** (for `StockfishOpponentEngine`), and retries the failed operation **once** cleanly (bounded to avoid infinite restart loops if the binary itself is broken).
  - Once `Close()` has been called explicitly, recovery MUST NOT respawn Stockfish; subsequent calls return a clear `ErrEngineClosed`.

### 5. Reusable test doubles
- Default analysis budgets used by later phases: `35000` nodes for `TopMoves`, `EvaluateMove`, `EvaluateBoard`, plan checks, and MultiPV-3 hints; `25000` nodes for `NullMoveThreat`. Callers may override `nodes` explicitly.
- `MaterialSnapshot(fen)` returns captured-piece lists and White/Black material totals (`P=1, N=3, B=3, R=5, Q=9`) so the React UI never recounts material from chess rules.
- Export `FakeAnalysisEngine` and `FakeOpponentEngine` helpers that validate move legality with `corentings/chess/v3`, avoid mutating caller positions, and return deterministic canned evaluations/moves for fast `go test -race` suites in Phases 4–11.

## Risks / Trade-offs

- **[Stockfish version differences in `UCI_Elo` minimum]** → Parse Stockfish's `option name UCI_Elo ... min X max Y` during UCI handshake and clamp configured Elo cleanly to `[min, max]`.
- **[Subprocess leaks or mid-game crashes/hangs]** → Both Stockfish wrappers send `quit`, wait with a bounded timeout, fall back to process kill if unresponsive, make `Close()` idempotent (blocking future respawns with `ErrEngineClosed`), and automatically recover once on unexpected EOF or unresponsive hang by respawning and re-applying `OpponentConfig`.
