# Design: Plan Mode (Deterministic Engine Checker and UI)

## Context

See `proposal.md` for motivation. This is Phase 5 of the greenfield chess teaching system. From Phases 1–4, we already have:
- `AnalysisEngine`, `classify_move`, and `line_frames` in `src/engine.py` (thread-safe, board-copying).
- `CoachStore` in `src/storage.py` (`coaching_metrics` table).
- `ChessCoachSession` in `src/web_app.py` (with `self.board`, `self.history`, `self.generation`, `self.analysis_engine`).
- `previewState`, `animatePieceGlide`, and the pawn promotion picker in `src/web_ui.html`.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess legality, move generation, promotion handling, material counting, and evaluation inside Python (`python-chess` + `AnalysisEngine`) with zero duplicated chess rules in JavaScript.
- Make `src/plan_checker.py` completely deterministic and testable offline (no LLM calls), supporting both `FakeAnalysisEngine` unit tests and real `StockfishAnalysisEngine` integration tests.
- Verify behavior against all 5 real-game Black test positions.

**Non-Goals:**
- LLM narration, Nudge/Pointer/Answer progressive hints, or Socratic Hints (Phase 6).
- Conversational chat or saved plan branches / PGN variation export (Phase 7).

## Decisions

### 1. Server-side legal move helper for planning steps (`POST /api/plan/legal`)
- **Decision**: Expose a read-only endpoint `POST /api/plan/legal` taking `{ generation, moves }` that replays `moves` on a copy of `session.board` and returns `{ fen, turn, last_move, check_square, legal_moves, ply_count, san_list, is_game_over, termination }` (using the exact same `legal_moves` promotion-aware shape `renderBoard()` already consumes).
- When `is_game_over` is `true` (e.g. a planned line ends in checkmate or stalemate before 8 plies), `legal_moves` is empty and the UI stops further stepping cleanly while allowing **Undo**, **Done**, or **Cancel**.

### 2. Modular `src/plan_checker.py` over `AnalysisEngine`
- **Decision**: Create `src/plan_checker.py` exporting `check_plan(analysis_engine, board_copy, uci_moves, note="", nodes=35000)` supporting `1 <= len(uci_moves) <= 8`:
  - **Player's move (even plies 0, 2, 4, ... relative to plan start)**:
    - Run `analysis_engine.top_moves(sim, k=1, nodes=nodes)` for `best_packed` and `analysis_engine.evaluate_move(sim, move, nodes=nodes)` for `played_packed` (reusing `best_packed` if `same_move`), then `classify_move(best_packed["score"], played_packed["score"], same_move)`.
    - **Non-nitpicky break threshold**: A player move breaks the plan when `grade["code"] in ("mistake", "blunder")` (`loss_cp >= 110`, missed mate, or allowed mate). `best`, `excellent`, `good`, and minor inaccuracies below the break threshold do not trigger a break on their own.
    - When a player move loses value (`loss_cp >= 55` or mate swing), extract from `played_packed["pv"]`:
      - `refutation_uci` / `refutation_san` (`pv[1]`), follow-up line `refutation_line_san` (`pv[1:6]`), and clickable `refutation_frames` via `line_frames(...)`.
      - `net_material_change`: deterministic piece-value delta (`P=1, N=3, B=3, R=5, Q=9`) from the player's perspective over the forcing prefix of the refutation PV (captures/promotions until quiet).
      - `punishing_facts` from `python-chess` on `sim_after_player_move`: `piece`, `from_square`, `to_square`, `is_capture`, `captured_piece`, `gives_check`, `was_last_to_move` (checked against `sim_before_player_move.peek().to_square == refutation.from_square` when `move_stack` is non-empty, or against the prior opponent ply inside the plan).
  - **Opponent's predicted move (odd plies 1, 3, 5, ...)**:
    - If `sim.legal_moves.count() == 1` -> `opp_class = "forced"`.
    - Otherwise compare `best_packed` vs `played_packed` from the opponent's POV via `classify_move`:
      - `same_move` or `loss_cp < 20` -> `"best"`
      - `loss_cp < 110` (and no missed/allowed mate) -> `"reasonable"`
      - `loss_cp >= 110` or missed/allowed mate -> `"mistake"` (a mistake the player is hoping for)
    - Whenever `opp_class != "best"` (and not `forced`), record `best_reply_san` / `best_reply_uci` / `best_reply_line_san` / `best_reply_frames` and evaluate how the player's plan fares against `best_reply`:
      - Check whether the player's intended next move in the plan is still legal after `best_reply`, and evaluate the resulting position from the player's POV (`plan_vs_best`: `"holds"`, `"fails"`, or `"illegal_followup"`).
- **First break point & overall verdict (clarified Position 5 semantics)**:
  - Walk plies in order:
    - First player move that breaks (`mistake`/`blunder`) -> `holds = False`, `break_ply = ply_index`, `break_kind = "player_blunder"`.
    - First opponent move classified as `"mistake"` where `best_reply` actually refutes/breaks the player's line (`plan_vs_best != "holds"`, e.g. `Bxf7+` against `Na5, Qa4, Nxc4`) -> `holds = False`, `break_ply = ply_index`, `break_kind = "hopeful_opponent_move"`.
    - If all player moves are sound and a predicted opponent move is a `"mistake"` whose `best_reply` does NOT refute the player's underlying move (e.g. if `Bd3` in Position 5 keeps a sound position even against White's best reply, while `Qxb7` allows `Qxf1#`) -> `holds = True`, `break_ply = None`, `opponent_had_better = True`, noting White's stronger replies while confirming the player's first move is sound and `Qxf1#` works if `Qxb7` is played. (Always trust Stockfish's real evaluation when running the 5 FEN tests and report any discrepancy.)

### 3. Template builder for LLM-free verdicts
- `render_plan_templates(result)` in `src/plan_checker.py` produces:
  - Per-move plain-English sentence (e.g. `"1... Ng4+ — Blunder (-310 cp). White's pawn on h3 takes your knight with hxg4, winning a knight."`).
  - Overall summary (`"Your plan breaks at move 3 (Ng4+)..."` or `"Your plan holds..."`).

### 4. UI planning state and **Show me** replay in `src/web_ui.html`
- `planState`: `{ active, startFen, generation, moves: [{ uci, san, from, to, fen }], legalMoves, isGameOver, note }`.
- While `planState.active`, `renderBoard()` renders `planState` via the preview layer with interactive play wired to `planState.legalMoves` (including the shared pawn promotion picker when a planning pawn reaches the back rank) and routes moves to `stepPlanMove()` rather than `/api/move`.
- **Show me** steps `previewState` through each planned move up to `break_ply` using `animatePieceGlide`, pauses briefly at the break square, plays the refutation (`refutation_frames` or `best_reply_frames`), pauses, and returns to the live board (cancellable on any user interaction).

## Risks / Trade-offs

- **[Stockfish latency on 8-ply plans]** → Tuning the per-ply budget (`30k–40k` nodes) and skipping the second search when `same_move` keeps 6–8 ply plan checks fast (~1.5–2.5s) while staying tactically sharp.
- **[Last-moved-piece detection from raw FEN]** → A bare FEN string does not encode the previous move, so `was_last_to_move` is `True`/`False` when move history (`board.move_stack` or earlier plies in the plan) is present, and `None` when unknown from a standalone FEN.
