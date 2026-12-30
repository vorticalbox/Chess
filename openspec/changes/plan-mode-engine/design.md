# Design: Plan Mode (Deterministic Engine Checker and UI)

## Context

See `proposal.md` for motivation. In `src/web_ui.html`, `previewState` (`{ fen, lastMove, label, ply }`) already renders non-live board positions without mutating `game`. However, `game.legal_moves` only contains legal moves for the current live board (`session.board`), and `src/web_ui.html` intentionally uses no chess.js or web framework. In `src/web_app.py`, `ChessCoachSession` maintains `self.board` (with full `move_stack`), `self.generation`, `self.lock`, `self.engine_lock`, and `self.coach_engine`, and already uses `search`, `pack`, and `classify_move`.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess legality, move generation, material counting, and evaluation inside Python (`python-chess` + Stockfish) with zero duplicated chess rules in JavaScript.
- Make `src/plan_checker.py` completely deterministic and testable offline (no LLM calls).
- Reuse `previewState` and `animatePieceGlide` in `src/web_ui.html` so Plan mode and **Show me** replay integrate naturally without restyling the UI.
- Verify behavior against all 5 real-game Black test positions from the task specification.

**Non-Goals:**
- LLM narration, Nudge/Pointer/Answer progressive hints, or Socratic Hint rework (Phase 3).
- Conversational chat or persistent saved plan branches / PGN variation export (Phase 4).
- Adding `chess.js` or any frontend build/framework tooling.

## Decisions

### 1. Server-side legal move helper for planning steps (`POST /api/plan/legal`)
- **Decision**: Add a tiny read-only endpoint `POST /api/plan/legal` taking `{ generation, moves }` that replays `moves` on a copy of `session.board` and returns `{ fen, turn, last_move, check_square, legal_moves, ply_count, san_list }` (the exact same `legal_moves` map shape `renderBoard()` already consumes).
- **Alternative considered**: Implementing a client-side legal move generator in `web_ui.html`. Rejected because pins, castling rights, en passant, promotions, and check evasions are error-prone to reimplement in JS and violate the principle that `python-chess` does the chess. Localhost round-trip for `python-chess` legal move generation is `<2 ms`.

### 2. Modular `src/plan_checker.py` using existing primitives
- **Decision**: Create `src/plan_checker.py` exporting `check_plan(engine, board_copy, uci_moves, note="", nodes=35000)` so it can be unit-tested directly against FEN fixtures as well as called from `ChessCoachSession.check_plan()` under `self.engine_lock`.
- **Per-ply analysis**:
  - **Player's move (even plies 0, 2, 4, ... relative to plan start)**:
    - Run `search(engine, sim, nodes, 1, None)` for `best_packed` and `search(engine, sim, nodes, 1, move)` for `played_packed` (reusing `best_packed` if `same_move`), then `classify_move(best_packed["score"], played_packed["score"], same_move)`.
    - **Non-nitpicky break threshold**: A player move breaks the plan when `grade["code"] in ("mistake", "blunder")` (i.e. `loss_cp >= 110`, missed mate, or allowed mate), or when it loses clear material/allows a decisive refutation. `good`, `excellent`, `best`, and minor inaccuracies below the break threshold do not trigger a break on their own.
    - When a player move loses value (`loss_cp >= 55` or mate swing), extract from `played_packed["pv"]`:
      - `refutation_uci` / `refutation_san` (`pv[1]`), follow-up line `refutation_line_san` (`pv[1:6]`), and clickable `refutation_frames` (`line_frames`).
      - `net_material_change`: deterministic piece-value delta (`P=1, N=3, B=3, R=5, Q=9`) from the player's perspective over the forcing prefix of the refutation PV (captures/promotions until quiet).
      - `punishing_facts` from `python-chess` on `sim_after_player_move`: `piece` (name of piece moving in `refutation_uci`), `from_square`, `to_square`, `is_capture`, `captured_piece`, `gives_check`, `was_last_to_move` (checked against `sim_before_player_move.peek().to_square == refutation.from_square` when `move_stack` is non-empty, or against the prior opponent ply inside the plan!).
  - **Opponent's predicted move (odd plies 1, 3, 5, ...)**:
    - If `sim.legal_moves.count() == 1` -> `opp_class = "forced"`.
    - Otherwise compare `best_packed` vs `played_packed` from the opponent's POV via `classify_move`:
      - `same_move` or `loss_cp < 20` -> `"best"`
      - `loss_cp < 110` (and no missed/allowed mate) -> `"reasonable"`
      - `loss_cp >= 110` or missed/allowed mate -> `"mistake"` (a mistake the player is hoping for)
    - Whenever `opp_class != "best"` (and not `forced`), record `best_reply_san` / `best_reply_uci` / `best_reply_line_san` / `best_reply_frames` and evaluate how the player's plan holds up against `best_reply`:
      - Check whether the player's intended next move in the plan is still legal after `best_reply`, and if legal, grade it or report the resulting position's evaluation from the player's POV (`plan_vs_best`: `"holds"`, `"fails"`, or `"illegal_followup"` with explanation facts).
- **First break point & overall verdict**:
  - Walk plies in order:
    - First player move that breaks (`mistake`/`blunder`) -> `break_ply = ply_index`, `break_kind = "player_blunder"`.
    - First opponent move classified as `"mistake"` where `best_reply` refutes or disrupts the player's plan -> `break_ply = ply_index`, `break_kind = "hopeful_opponent_move"`.
    - Special nuance for Position 5 (`Bd3, Qxb7, Qxf1#`): `Bd3` is sound (`holds` against best defense? Wait — verify with Stockfish!). If `Bd3` itself holds and `Qxb7` is an opponent mistake where White had better tries, report whether the underlying first move works and clearly note that White had better replies than `Qxb7` (trusting Stockfish if Stockfish disagrees with the human note).

### 3. Template builder for LLM-free verdicts
- **Decision**: Include `render_plan_templates(result)` in `src/plan_checker.py` producing:
  - Per-move plain-English sentence (e.g., `"1... Ng4+ — Blunder (-310 cp). White's pawn on h3 takes your knight with hxg4, winning a knight."` or `"2. Qxb7 — Mistake you're hoping for. White has better tries like ...; against Qxb7 your Qxf1# works."`).
  - Overall summary (`"Your plan breaks at move 3 (Ng4+)..."` or `"Your plan holds..."`).

### 4. UI planning state and **Show me** replay in `src/web_ui.html`
- **Decision**: Add a `planState` object in `src/web_ui.html`:
  - `active`: boolean
  - `startFen`, `generation`
  - `moves`: array of `{ uci, san, from, to, fen }`
  - `legalMoves`: map returned by `/api/plan/legal`
  - `note`: string from `"What are you trying to do?"`
  - While `planState.active`, `renderBoard()` uses `planState` (via `previewState` or equivalent preview rendering) with `interactivePlay = true` wired to `planState.legalMoves` instead of `game.legal_moves`, and routes clicks/drops to `stepPlanMove()` rather than `submitMove()`.
  - **Show me** sets a replay token and steps `previewState` through each planned move up to `break_ply` using `animatePieceGlide`, pauses briefly at the break square, plays the refutation move(s) (either `refutation_frames` for a player blunder or `best_reply_frames` for a hopeful opponent move), pauses, and clears `previewState` back to the live board.

## Risks / Trade-offs

- **[Stockfish latency on 8-ply plans]** → 8 plies × 2 searches (`best` + `played`) = up to 16 searches. Using a tuned node budget (e.g. `30k–40k` nodes per ply, skipping the second search when `same_move`) keeps a 6–8 ply plan check under ~1.5–2.5 seconds while staying accurate on tactical refutations.
- **[Test position notes vs Stockfish truth]** → Prompt explicitly states: *"Compare moves, captures and grades, not exact engine scores, because those change with version and depth. If Stockfish disagrees with my notes, trust Stockfish and tell me."* Implementation must run Stockfish on all 5 FENs during Task 2.3 and document any discrepancy.
- **[Last-moved-piece detection from raw FEN]** → A bare FEN string does not encode the previous move, so `was_last_to_move` is `True`/`False` when move history (either `board.move_stack` or earlier plies in the plan) is present, and `None`/`False` when unknown from a standalone FEN.
