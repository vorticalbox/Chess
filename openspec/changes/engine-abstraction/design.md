# Design: Chess Engine Abstraction Layer

## Context

See `proposal.md` for motivation. This is Phase 1 of the greenfield chess teaching system. Every downstream feature depends on thread-safe full-strength analysis (for move grading, multi-ply plan checking, MultiPV-3 hints, and null-move threat detection) and an isolated strength-limited opponent engine (for static levels and adaptive 600–2400+ tuning).

## Goals / Non-Goals

**Goals:**
- Provide small, idiomatic Python `Protocol` interfaces (`AnalysisEngine`, `OpponentEngine`) in `src/engine.py` using only stdlib + `python-chess`.
- Guarantee board immutability: every engine method operates on a copy of the caller's `chess.Board`.
- Centralize score packing, centipawn-loss calculation, `classify_move()`, `LEVELS`, and `line_frames()` so all phases share one consistent evaluation contract.
- Support both named presets and custom adaptive configs (including sub-1320 MultiPV soft selection) directly inside `StockfishOpponentEngine`.
- Supply clean, `python-chess`-validated `FakeAnalysisEngine` and `FakeOpponentEngine` test doubles.

**Non-Goals:**
- Supporting asynchronous `asyncio` UCI engines (the server uses `ThreadingHTTPServer` + blocking worker threads).
- Implementing Maia or other alternative engines in Phase 1 (only ensuring `OpponentEngine` makes them easy to plug in later).

## Decisions

### 1. Split `AnalysisEngine` and `OpponentEngine` protocols
- **Decision**: Define two focused `typing.Protocol` classes in `src/engine.py`:
  - `AnalysisEngine`:
    - `name: str`
    - `top_moves(board: chess.Board, k: int = 1, nodes: int = 70000) -> list[dict]`
    - `evaluate_move(board: chess.Board, move: chess.Move, nodes: int = 70000) -> dict`
    - `evaluate_board(board: chess.Board, nodes: int = 40000) -> dict` (White-POV packed score `{"mate": int}` or `{"cp": int}` plus terminal status if game over)
    - `null_move_threat(board: chess.Board, nodes: int = 25000) -> dict | None` (returns `None` if `board.is_check()` or flipped board is invalid)
    - `close() -> None`
  - `OpponentEngine`:
    - `configure(config: dict) -> None`
    - `play_move(board: chess.Board, config: dict | None = None) -> dict` (`{"move": chess.Move, "score_white": dict | None}`)
    - `close() -> None`
- **Alternative considered**: One combined `ChessEngine` class holding both Stockfish processes. Rejected because coaching analysis (always full strength) and opponent play (strength-limited, potentially swappable to Maia or a custom beginner sampler) have independent locks, independent lifecycles, and different substitution needs.

### 2. Normalized packed line dicts & deterministic grading
- Each line returned by `top_moves()` and `evaluate_move()` has the uniform dict shape:
  - `score`: side-to-move packed score `{"cp": int}` or `{"mate": int}`
  - `score_white`: White-POV packed score `{"cp": int}` or `{"mate": int}`
  - `depth`: `int`, `nodes`: `int`, `bound`: `"exact" | "lower" | "upper"`
  - `pv`: list of UCI strings, `san`: list of SAN strings generated on a board copy
- `classify_move(best_score, played_score, same_move)` computes `loss_cp` (clamped `>= 0`), detects missed/allowed mate swings, and returns `{"code": ..., "label": ..., "loss_cp": int}` with clean thresholds:
  - `same_move` or `loss_cp == 0` -> `best`
  - `loss_cp < 20` -> `excellent`
  - `loss_cp < 55` -> `good`
  - `loss_cp < 110` -> `inaccuracy`
  - `loss_cp < 220` -> `mistake`
  - `loss_cp >= 220` (or allowed/missed decisive mate) -> `blunder`
- `line_frames(board, uci_moves)` steps a copy of `board` through legal UCI moves and returns `[{"uci", "san", "from", "to", "fen", "check_square"}]` so the frontend never implements chess rules.

### 3. Internal locking and custom opponent configs
- `StockfishAnalysisEngine` owns an internal `threading.RLock()` and `StockfishOpponentEngine` owns an internal `threading.Lock()`.
- `LEVELS` defines named presets (`beginner`, `casual`, `club`, `intermediate`, `advanced`, `master`, `max`) using `Skill Level` + `depth` below Stockfish's ~1320 `UCI_Elo` floor and `UCI_LimitStrength` + `UCI_Elo` above 1320.
- `StockfishOpponentEngine.play_move(board, config)` also supports custom adaptive configs containing `multipv` and `soft_pick` / `temperature_cp` (used by Phase 10's 600–950 beginner ladder to sample among non-blunder/non-mate-in-1 candidates smoothly without exposing raw UCI calls to `web_app.py`).

### 4. Cross-platform binary discovery
- `find_stockfish(explicit=None)`:
  1. `explicit` argument or `STOCKFISH` env var
  2. `<repo_root>/engines/` directory: check `stockfish*.exe` (Windows) and executable `stockfish*` files (macOS/Linux)
  3. `shutil.which("stockfish")`
  - Raise a clear `FileNotFoundError` explaining how to install Stockfish or set `STOCKFISH=/path/to/stockfish`.

### 5. Reusable test doubles
- Export `FakeAnalysisEngine` and `FakeOpponentEngine` in `src/test_helpers.py` (or `src/engine.py` / `src/test_engine.py`) that validate move legality with `python-chess`, copy boards safely, and return deterministic canned evaluations/moves for fast unit tests in Phases 4–10.

## Risks / Trade-offs

- **[Stockfish version differences in `UCI_Elo` minimum]** → Stockfish 16–19 clamp `UCI_Elo` around 1320; clamping `UCI_Elo` against the engine's reported option min/max (`engine.options["UCI_Elo"].min`) avoids UCI errors across Stockfish versions.
- **[Subprocess leaks on crash or test teardown]** → Both Stockfish wrappers implement context managers (`__enter__`/`__exit__`) and idempotent `close()` catching already-terminated engine errors cleanly.
