# Design: Conversational Plan Chat and Saved Plan Branches

## Context

See `proposal.md` for motivation. This is Phase 7 of the greenfield chess teaching system. By Phase 7 we have:
- `AnalysisEngine`, `OpponentEngine`, `classify_move`, `line_frames` (`src/engine.py`, Phase 1)
- Multi-provider `src/llm.py` with fallback logging (Phase 2)
- `CoachStore` with `plan_branches` and `chat_messages` tables (`src/storage.py`, Phase 3)
- Runnable Play app (`src/web_app.py` + `src/web_ui.html`, Phase 4)
- Deterministic `check_plan()` and Plan mode UI (Phase 5)
- Progressive `coach_plan()`, Socratic hints, and `verify_plan_output()` (Phase 6)

## Goals / Non-Goals

**Goals:**
- Route every chat move/line suggestion deterministically through `python-chess` + `AnalysisEngine` (`check_plan`) BEFORE the LLM sees it.
- Fail closed on ambiguous move references by asking the player to play the line on the board in Plan mode.
- Persist both `plan_branches` and `chat_messages` to SQLite via `CoachStore` so restarting or reopening a past game restores all saved plans and visible chat history.
- Export clean, `python-chess`-valid PGN variations with comments without corrupting mainline moves on leaf-anchored plans.

**Non-Goals:**
- Playable move-tree forks or SVG coach tool calls (Phase 8).
- Letting the LLM execute moves on the live board or alter game state.
- Free-form natural-language move guessing.

## Decisions

### 1. Deterministic move/line extraction and ambiguity detection (`src/plan_chat.py`)
- Before calling `src/llm.chat()` on a user chat message, run `extract_chat_moves(board, text)` with four explicit outcomes:
  1. `kind == "none"`: pure conceptual/follow-up question about the current position or active checked plan. Proceed directly to grounded LLM reply.
  2. `kind == "line"` (`uci_moves: list[str]`, 1–8 plies): unambiguous legal move(s) parsed via strict SAN/UCI matching on a board copy. Run `check_plan(analysis_engine, board.copy(), uci_moves)` first, attach the verified `chat_plan_result` to the prompt, and verify the LLM response against it.
  3. `kind == "illegal"` (`token: str`): a clear move token (e.g. `Qh5` or `e2e5`) that is illegal on the board copy -> return a deterministic reply stating it is illegal in this position.
  4. `kind == "ambiguous"`: move-intent phrasing (`"what if"`, `"what about"`, `"could I"`, `"instead"`, `"move my"`, `"push"`, `"take with"`, `"play"`, `"capture"`) or `chess.AmbiguousMoveError` (e.g. `Rd1` when two rooks can reach `d1`) without resolving to an unambiguous legal sequence -> return an immediate deterministic response asking the user to play the idea on the board in **Plan** mode (zero guessing, zero LLM call).

### 2. SQLite-persisted chat history vs active LLM context
- Maintain `self.chat_context = {"generation": int, "fen": str, "turns": list[dict]}` on `ChessCoachSession` for the active LLM prompt window (capped at last 6–8 turns for the current position).
- Persist every user message, coach reply (`fallback`, `fallback_reason`, `ui_actions_json`), and position-change divider to `CoachStore` (`chat_messages` table, scoped to `game_id`).
- Whenever `self.board.fen()`, `self.active_branch_id`, or `self.generation` changes (`play_human_move`, `undo`, branch switch), clear `self.chat_context` and append a persisted `role="divider"` entry (`"Position changed — new chat context"`) so visible history stays readable across reloads and past-game loads.
- Starting a **New Game** creates a fresh `game_id` row with an empty chat log while preserving the previous game's `chat_messages` and `plan_branches` intact in SQLite.

### 3. SQLite-persisted saved plan branches and PGN export
- Whenever `POST /api/plan/check` succeeds, persist a `plan_branches` row in `CoachStore` anchored to `(game_id, branch_id, ply_index)` containing `id`, `start_fen`, `moves_uci`, `moves_san`, `note`, `holds`, `break_ply`, and `result_json` (capped at 50 plans per game).
- **Undo & New Game semantics**:
  - `new_game()` starts a new `game_id` without deleting earlier games' saved plans in SQLite.
  - `undo()` removes/trims `plan_branches` in SQLite for the active `(game_id, branch_id)` whose `ply_index > len(self.history)` while keeping all plans at or before the current ply.
- **PGN Variation Export (`_export_pgn`)**:
  - Build `chess.pgn.Game()` mainline recording `nodes_by_ply[k]`.
  - For each saved plan anchored at `ply_index`:
    - **Before a played mainline move (`ply_index < len(self.history)`)**: attach via `parent_node.add_variation(move)` (since `parent_node` already has the real mainline child move, `add_variation()` creates a true secondary `( ... )` PGN variation!) with a sanitized `{ ... }` comment (stripping `{`/`}`) combining the note and verified verdict summary.
    - **At the current leaf (`ply_index == len(self.history)`, no real move played yet)**: append a sanitized PGN comment directly on the leaf node (`{ Planned line: 19... Qxf1+ 20. Kh2 Ng4+ | Note: keep checking | Verdict: ... }`) rather than calling `add_variation()` on an empty leaf (which `python-chess` would promote into the mainline!). Once a real move is played from that ply, subsequent exports emit it as a standard `( ... )` variation automatically.
  - Verify round-trip parseability with `chess.pgn.read_game(io.StringIO(pgn_text))`.

### 4. Socratic non-spoiling gating, verification, and fallback
- **Prompt-level withholding**: `chat_about_plan()` strips `best_move` (`best_san`, `best_uci`, `best_pv`) from the active plan and any newly checked chat-line payload by default (`allow_answer=False`).
- **Explicit answer unlock**: `allow_answer` becomes `True` only when the player explicitly asks for the answer/best move (explicit UI `reveal_answer: true` flag or unambiguous opt-in phrases like `"what's the best move"`, `"tell me the answer"`, `"what should I play instead"`) or has already unlocked **Answer** for that active plan/position.
- **Verification & fallback**: Reuse `verify_plan_output` (extended for chat turns) so every mentioned move, square, and capture is checked against the real board, active plan facts, and any newly checked chat line — rejecting hidden best-move leaks when `allow_answer=False` — retrying once and falling back to a deterministic non-spoiling template with `fallback: True`, `fallback_reason`, and `log_fallback()`.

## Risks / Trade-offs

- **[False positives in ambiguity detection on general conceptual questions]** → Distinguish move-suggestion phrasing (`"what if I play..."`, `"could I move my knight..."`) from non-move questions (`"why did that break?"`, `"what does their pawn guard?"`) and unit-test both categories explicitly.
- **[Restored chat log vs active LLM context after restart]** → On startup auto-resume or `POST /api/games/load`, restore the full visible `chat_messages` log for display while seeding `self.chat_context` ONLY from messages matching the resumed `(active_branch_id, current_fen)` after the last divider, keeping LLM context clean and bounded.
