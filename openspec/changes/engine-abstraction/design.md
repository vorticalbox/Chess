# Design: Chess Engine Abstraction Layer

## Context

See `proposal.md` for motivation. Right now `src/web_app.py` directly calls `chess.engine.SimpleEngine.popen_uci()` twice, holds `self.engine_lock` and `self.opp_lock`, and mixes UCI option calls (`UCI_LimitStrength`, `UCI_Elo`, `Skill Level`), `search(...)`, `pack(...)`, `analyse(...)`, and `play(...)` directly inside HTTP session logic. Meanwhile `src/studio_analysis.py` takes raw `(engine, engine_lock)` pairs. Adding a lean `src/engine.py` module creates a single clean seam for all chess-engine operations across Phases 4–9.

## Goals / Non-Goals

**Goals:**
- Provide small, idiomatic Python `Protocol` interfaces (`AnalysisEngine`, `OpponentEngine`) in `src/engine.py` with zero new dependencies.
- Reuse battle-tested `src/iterations.py::search` and `src/test_stockfish.py::pack` / `delta` inside `StockfishAnalysisEngine` so search behavior and eval consistency remain identical.
- Make `ChessCoachSession` testable without real Stockfish binaries where appropriate via constructor injection, while keeping real Stockfish integration tests running against the real binary.
- Keep `src/studio_analysis.py` working cleanly without a disruptive rewrite.

**Non-Goals:**
- Changing Stockfish search parameters, grading thresholds, or `classify_move()` semantics.
- Supporting asynchronous `asyncio` UCI engines (the server uses `ThreadingHTTPServer` + blocking threads).
- Implementing Maia or other alternative engines right now (only ensuring `OpponentEngine` makes them easy to plug in later).

## Decisions

### 1. Split `AnalysisEngine` and `OpponentEngine` protocols
- **Decision**: Define two focused `typing.Protocol` classes in `src/engine.py`:
  - `AnalysisEngine`:
    - `name: str`
    - `top_moves(board: chess.Board, k: int = 1, nodes: int = 70000) -> list[dict]`
    - `evaluate_move(board: chess.Board, move: chess.Move, nodes: int = 70000) -> dict`
    - `evaluate_board(board: chess.Board, nodes: int = 40000) -> dict` (White-POV packed score `{mate}` or `{cp}` or game-over status)
    - `null_move_threat(board: chess.Board, nodes: int = 25000) -> dict | None` (returns `None` if `board.is_check()` or flipped board is invalid)
    - `close() -> None`
  - `OpponentEngine`:
    - `configure(config: dict) -> None`
    - `play_move(board: chess.Board, config: dict) -> dict` (`{"move": chess.Move, "score_white": dict | None}`)
    - `close() -> None`
- **Alternative considered**: One combined `ChessEngine` class holding both Stockfish processes. Rejected because coaching analysis (always full strength) and opponent play (strength-limited, potentially swappable to Maia or a custom beginner sampler) have independent locks, independent lifecycles, and different substitution needs.

### 2. Internal locking + legacy compatibility bridge for `studio_analysis.py`
- `StockfishAnalysisEngine` owns an internal `threading.RLock()` (`self.lock`) and `StockfishOpponentEngine` owns an internal `threading.Lock()`.
- To avoid a large diff in `src/studio_analysis.py` right away, `StockfishAnalysisEngine` can expose its underlying `raw_engine` + `lock` property for existing `PgnReviewManager` / `analyze_fen_position` calls (or `studio_analysis.py` can gradually adopt `AnalysisEngine`), guaranteeing zero regressions in the existing PGN Review and FEN Analyzer tests.

### 3. Cross-platform binary discovery
- Extend discovery in `src/engine.py::find_stockfish(explicit=None)`:
  1. `explicit` argument or `STOCKFISH` env var
  2. `engines/` directory: check both `stockfish*.exe` (Windows) and executable `stockfish*` files (macOS/Linux)
  3. `shutil.which("stockfish")`
  - Keep `src/test_stockfish.py::engine_path` delegating to or matching this helper so existing scripts keep working.

### 4. Reusable test doubles
- Provide minimal `FakeAnalysisEngine` and `FakeOpponentEngine` helpers in `src/test_engine.py` (or a small test-helper module) that validate move legality with `python-chess` and return deterministic canned evaluations/moves, enabling fast unit tests for `ChessCoachSession`, `plan_checker`, `socratic_hint`, `plan_chat`, and `adaptive`.

## Risks / Trade-offs

- **[Keeping `build_coaching_record()` compatible with `AnalysisEngine`]** → `build_coaching_record()` calls `search(...)` with `low` and `high` node budgets and inspects `info["iteration"]`. Ensure `top_moves()` and `evaluate_move()` preserve the `"iteration"` field on returned packed dicts so `build_coaching_record()` works cleanly over `AnalysisEngine` without losing drift detection.
- **[Double-locking if a caller grabs `engine_lock` outside `AnalysisEngine`]** → Using `threading.RLock()` inside `StockfishAnalysisEngine` prevents self-deadlock if legacy bridge paths re-enter on the same thread.
