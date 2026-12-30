# Design: Conversational Plan Chat and Saved Plan Branches

## Context

See `proposal.md` for motivation. By Phase 4, the app has:
- Environment-configured multi-provider LLM transport (`src/preflight.py`: Ollama, OpenAI/OpenAI-compatible, Anthropic) with explicit fallback visibility (Phase 1).
- Deterministic `check_plan()` and Play-tab Plan mode UI (Phase 2).
- Progressive `coach_plan()`, Socratic hints, and dedicated `verify_plan_output()` (Phase 3).
- `ChessCoachSession` in `src/web_app.py` with `self.board`, `self.history`, `self.generation`, `self._export_pgn()`, and single-file SPA `src/web_ui.html`.

## Goals / Non-Goals

**Goals:**
- Route every chat move/line suggestion deterministically through `python-chess` + Stockfish BEFORE the LLM sees it.
- Fail closed on ambiguous move references by asking the player to play the line on the board in Plan mode.
- Keep all saved plan branches in session memory (matching `ChessCoachSession` and `PgnReviewManager`) and export clean, `python-chess`-valid PGN variations with comments.
- Keep the chat panel compact and integrated beside the Play board without restyling the UI or adding a web framework.

**Non-Goals:**
- Multi-user accounts or remote sync (local SQLite persistence is handled by `sqlite-persistence`).
- Letting the LLM execute moves on the live board or alter game state.
- Free-form natural-language move guessing (e.g., inferring `"my knight"` without an unambiguous legal move).

## Decisions

### 1. Deterministic move/line extraction and ambiguity detection (`src/plan_chat.py`)
- **Decision**: Before calling the LLM on a user chat message, run a deterministic analyzer `extract_chat_moves(board, text)` with three possible outcomes:
  1. `kind == "none"`: pure conceptual/follow-up question about the current position or active checked plan (no new move proposed). Proceed directly to grounded LLM reply using current position + active checked plan facts.
  2. `kind == "line"` (with `uci_moves: list[str]`): one or more unambiguous legal moves (parsed via strict SAN/UCI token matching against a board copy, supporting comma/space-separated short lines like `"Qxf1+, Kh2, Rd8"` or single moves like `"What about Qxe5?"`, up to 8 plies). Run `check_plan(engine, board.copy(), uci_moves)` under `engine_lock`, attach the verified `chat_plan_result` to the LLM prompt, and verify the LLM response against it (using Phase 3's plan verifier).
  3. `kind == "illegal"` (with `token: str`): a clear move token (e.g. `Qh5` or `e2e5`) that is illegal on the board copy -> reply deterministically stating it is illegal in this position.
  4. `kind == "ambiguous"`: user message contains move-intent language (`"what if"`, `"what about"`, `"could I"`, `"instead"`, `"move my"`, `"push"`, `"take with"`, `"play"`, `"capture"`) or an ambiguous SAN (e.g. `python-chess` `AmbiguousMoveError` like `Rd1` when two rooks can reach `d1`) without resolving to an unambiguous legal move sequence -> return an immediate deterministic coaching response asking the user to play the idea on the board with **Plan** (zero guessing, zero wasted/hallucinated LLM call).
- **Alternative considered**: Asking the LLM to translate natural language into UCI moves and then validating. Rejected because letting the LLM guess ambiguous moves violates *"If my words are ambiguous, ask me to play it on the board. Never guess."*

### 2. Chat context lifecycle vs visible UI history
- **Decision**:
  - Maintain `self.chat_context = {"generation": int, "fen": str, "turns": list[dict]}` on `ChessCoachSession` (or pass `context_turns` scoped to `(generation, fen)` from the client and validate `(generation, fen)` on the server).
  - Whenever `self.board.fen()` or `self.generation` changes (`play_human_move`, `undo`, `new_game`), reset `self.chat_context` on the backend.
  - On the frontend (`src/web_ui.html`), keep an append-only `chatLog` array for the current game so previous messages remain visible above a subtle `"Position changed — new chat context"` divider (cleared only on New Game).
  - Cap in-context turns sent to the LLM (e.g. last 6–8 turns for the current position) so prompts stay well inside `num_ctx=4096`.

### 3. Saved plan branches data model and PGN export
- **Decision**: Store `self.plan_branches: list[dict]` on `ChessCoachSession` (exposed in `session.state()["plan_branches"]`), where each branch holds:
  - `id` (monotonic or short UUID, e.g. `plan-1`)
  - `ply_index` (number of plies played on the mainline before this plan started, `0..len(self.history)`)
  - `start_fen`
  - `moves_uci`, `moves_san`
  - `note` (user's optional `"What are you trying to do?"` text)
  - `summary` (verified verdict summary, `holds`, `break_ply`)
  - `result` (full checked plan dict so reopening renders move-by-move verdicts and **Show me** without re-running Stockfish)
- **Undo & New Game semantics**:
  - On `new_game()`: reset `self.plan_branches = []`.
  - On `undo()`: keep branches whose `ply_index <= len(self.history)` and drop branches anchored past the undone plies (since their starting node no longer exists in the mainline).
- **PGN Variation Export (`_export_pgn`)**:
  - Build the `chess.pgn.Game()` mainline while recording `nodes_by_ply[i]` (`nodes_by_ply[0] = game`, `nodes_by_ply[k]` after ply `k`).
  - For each saved branch with `ply_index` in `nodes_by_ply`:
    - Attach its move sequence via `parent_node.add_variation(move)` (starting from `nodes_by_ply[branch["ply_index"]]`, checking legality on `parent_node.board()` as a safety guard).
    - Attach a sanitized PGN comment (stripping `{` and `}` so PGN syntax never breaks) on the first variation node combining the user's note (if non-empty) and the verified verdict summary (e.g. `Note: keep checking | Plan breaks at 3... Ng4+ (hxg4 takes the knight)`).
  - Verify round-trip parseability with `chess.pgn.read_game(io.StringIO(pgn_text))`.

### 4. Socratic non-spoiling gating, verification, and fallback
- **Prompt-level withholding**: `chat_about_plan()` strips `best_move` (`best_san`, `best_uci`, `best_pv`) from the active plan and any newly checked chat-line payload by default (`allow_answer=False`), passing only the player's line, what breaks/refutes it, and board threat/defender facts so the coach guides the player to spot the hole themselves.
- **Explicit answer unlock**: `allow_answer` becomes `True` only when the player explicitly asks for the answer/best move (detected via explicit request flag `reveal_answer: true` from UI or unambiguous opt-in phrases like `"what's the best move"`, `"tell me the answer"`, `"what should I play instead"`) or when the player has already revealed **Answer** for that active plan/position.
- **Verification & fallback**: Reuse Phase 3's grounded verification logic (`verify_plan_output` extended for chat turns) so every move, square, and capture mentioned in chat is checked against the real board, active plan facts, and any newly checked chat line — and when `allow_answer=False`, any leak of the hidden better move is rejected — retrying once and falling back to a deterministic non-spoiling template marked `fallback: true` on failure or LLM outage.

## Risks / Trade-offs

- **[False positives in ambiguity detection on general conceptual questions]** → Distinguish move-suggestion phrasing (`"what if I play..."`, `"could I move my knight..."`) from non-move questions (`"why did that break?"`, `"what does their pawn guard?"`). Unit-test both categories explicitly so conceptual questions go to the grounded coach while ambiguous move proposals prompt the user to use **Plan** on the board.
- **[Saved plan branch anchored at the current end of the game]** → In `python-chess`, `add_variation()` on the final mainline node makes the first variation the new mainline unless handled carefully! Specifically, if a plan starts at `ply_index == len(self.history)` (before the player has committed a real move), adding a variation directly makes it look like a mainline move unless the mainline move comes first or we handle end-of-game branches properly (e.g., if `parent_node.variations` is empty and no real move was played yet, comment the root/leaf or wait—in PGN, a variation only exists alongside a mainline move or as a variation off a played move). Document and test both cases: plans anchored before a played mainline move (true PGN `( ... )` variation) and plans anchored at the current leaf position (recorded cleanly as a comment or variation without corrupting the real game moves).
- **[Memory growth during long games]** → Cap saved plan branches per game at a generous bound (e.g. 50 branches) so memory remains tiny.
