# Design: Plan Mode (Deterministic Engine Checker and UI)

## Context

This is Phase 5 of the greenfield Go + Laravel Go chess teaching system. From Phases 1–4, we already have:
- `AnalysisEngine`, `ClassifyMove`, and `LineFrames` in the Go engine abstraction layer (concurrency-safe, board-copying).
- `CoachStore` in the Laravel Go SQLite persistence layer (`coaching_metrics` table).
- `ChessCoachSession` in the Laravel Go backend (active board, move history, `generation`, `AnalysisEngine`).
- Non-destructive preview-board state, piece-glide animation, and the pawn promotion picker in the Inertia + React + TypeScript Play UI.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess legality, move generation, promotion handling, material counting, and evaluation inside Go (`corentings/chess/v3` + `AnalysisEngine`) with zero duplicated chess rules in TypeScript.
- Make the plan checker completely deterministic and testable offline (no LLM calls), supporting both `FakeAnalysisEngine` unit tests and real `StockfishAnalysisEngine` integration tests.
- Verify behavior against all 5 real-game Black test positions.

**Non-Goals:**
- LLM narration, Nudge/Pointer/Answer progressive hints, or Socratic Hints (Phase 6).
- Conversational chat or saved plan branches / PGN variation export (Phase 7).

## Decisions

### 1. Server-side legal move helper for planning steps (`POST /api/plan/legal`)
- **Decision**: Expose a read-only Laravel Go endpoint `POST /api/plan/legal` taking `{ generation, moves }` that replays `moves` on a cloned board copy and returns `{ fen, turn, last_move, check_square, legal_moves, ply_count, san_list, is_game_over, termination }` (using the exact same promotion-aware `legal_moves` shape the React Play board already consumes).
- When `is_game_over` is `true` (checkmate, stalemate, insufficient material, threefold, or fifty-move before 8 plies), `legal_moves` is empty and the UI stops further stepping cleanly while allowing **Undo**, **Done**, or **Cancel**.

### 2. Modular Go plan checker over `AnalysisEngine`
- **Decision**: Export `CheckPlan(ctx, analysisEngine, boardCopy, uciMoves, note, nodes)` (default `nodes=35000`) supporting `1 <= len(uciMoves) <= 8`. The human is always the first mover in a plan: ply 0 is the human's move even when the human is Black. Plans may start only on the human's turn in an active game.
  - **Player's move (even plies 0, 2, 4, ... relative to plan start)**:
    - Run `analysisEngine.TopMoves(ctx, sim, 1, opts)` for `bestPacked` and `analysisEngine.EvaluateMove(ctx, sim, move, opts)` for `playedPacked` (reusing `bestPacked` if `sameMove`), then `ClassifyMove(bestPacked.Score, playedPacked.Score, sameMove)`.
    - **Non-nitpicky break threshold**: A player move breaks the plan when `grade.Code` is `"mistake"` or `"blunder"` (`loss_cp >= 110`, missed mate, or allowed mate). `best`, `excellent`, `good`, and minor inaccuracies below the break threshold do not trigger a break on their own.
    - When a player move loses value (`loss_cp >= 55` or mate swing), extract from `playedPacked.PV`:
      - `refutation_uci` / `refutation_san` (`pv[1]`), follow-up line `refutation_line_san` (`pv[1:6]`), and clickable `refutation_frames` via `LineFrames(...)`.
      - `net_material_change`: deterministic piece-value delta (`P=1, N=3, B=3, R=5, Q=9`) from the player's perspective over the forcing prefix of the refutation PV (captures/promotions until quiet).
      - `punishing_facts` from `corentings/chess/v3` on `simAfterPlayerMove`: `piece`, `from_square`, `to_square`, `is_capture`, `captured_piece`, `gives_check`, `was_last_to_move` (checked against the prior move's destination square when move history is non-empty, or against the prior opponent ply inside the plan).
  - **Opponent's predicted move (odd plies 1, 3, 5, ...)**:
    - If `len(sim.ValidMoves()) == 1` -> `opp_class = "forced"`.
    - Otherwise compare `bestPacked` vs `playedPacked` from the opponent's POV via `ClassifyMove`:
      - `sameMove` or `loss_cp < 20` -> `"best"`
      - `loss_cp < 110` (and no missed/allowed mate) -> `"reasonable"`
      - `loss_cp >= 110` or missed/allowed mate -> `"mistake"` (a mistake the player is hoping for)
    - Whenever `opp_class != "best"` (and not `forced`), record `best_reply_san` / `best_reply_uci` / `best_reply_line_san` / `best_reply_frames` and evaluate how the player's plan fares against `best_reply`:
      - Check whether the player's intended next move in the plan is still legal after `best_reply`, and evaluate the resulting position from the player's POV (`plan_vs_best`: `"holds"`, `"fails"`, or `"illegal_followup"`).
- **First break point & overall verdict (clarified Position 5 semantics)**:
  - Walk plies in order:
    - First player move that breaks (`mistake`/`blunder`) -> `holds = false`, `break_ply = plyIndex`, `break_kind = "player_blunder"`.
    - First opponent move classified as `"mistake"` where `best_reply` actually refutes/breaks the player's line (`plan_vs_best != "holds"`, e.g. `Bxf7+` against `Na5, Qa4, Nxc4`) -> `holds = false`, `break_ply = plyIndex`, `break_kind = "hopeful_opponent_move"`.
    - If all player moves are sound and a predicted opponent move is a `"mistake"` whose `best_reply` does NOT refute the player's underlying move (e.g. if `Bd3` in Position 5 keeps a sound position even against White's best reply, while `Qxb7` allows `Qxf1#`) -> `holds = true`, `break_ply = nil`, `opponent_had_better = true`, noting White's stronger replies while confirming the player's first move is sound and `Qxf1#` works if `Qxb7` is played. (Always trust Stockfish's real evaluation when running the 5 FEN tests and report any discrepancy.)

### 3. Template builder for LLM-free verdicts
- `RenderPlanTemplates(result)` produces:
  - Per-move plain-English sentence (e.g. `"1... Ng4+ — Blunder (-310 cp). White's pawn on h3 takes your knight with hxg4, winning a knight."`).
  - Overall summary (`"Your plan breaks at move 3 (Ng4+)..."` or `"Your plan holds..."`).

### 4. UI planning state and **Show me** replay
- Planning state: `{ active, startFen, generation, moves: [{ uci, san, from, to, fen }], legalMoves, isGameOver, note }`.
- While planning is active, the board renders via the preview layer with interactive play wired to the planning legal moves (including the shared pawn promotion picker when a planning pawn reaches the back rank) and routes moves to `/api/plan/legal` rather than `/api/move`.
- **Show me** steps the preview board through each planned move up to `break_ply` using piece-glide animation, pauses briefly at the break square, plays the refutation (`refutation_frames` or `best_reply_frames`), pauses, and returns to the live board (cancellable on any user interaction).
- `POST /api/plan/check` returns an in-memory `plan_id` UUID so Phase 6 can coach the same result without re-running Stockfish. SQLite `plan_branches` persistence begins in Phase 7.
- `Escape` exits Plan Mode, matching `openspec/ui-design.md`.

## Risks / Trade-offs

- **[Stockfish latency on 8-ply plans]** → Tuning the per-ply budget (`30k–40k` nodes) and skipping the second search when `same_move` keeps 6–8 ply plan checks fast (~1.5–2.5s) while staying tactically sharp.
- **[Last-moved-piece detection from raw FEN]** → A bare FEN string does not encode the previous move, so `was_last_to_move` is `*bool` (`true`/`false` when move history or earlier plies in the plan are present, and `nil` when unknown from a standalone FEN).
