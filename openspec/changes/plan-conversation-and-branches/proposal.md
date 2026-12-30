# Proposal: Conversational Plan Chat and Saved Plan Branches

## Why

Once a player gets feedback on a plan in Phase 6, they want to talk back — ask follow-up questions ("What if I played X instead?", "Why does my bishop not defend that square?"), test alternative lines without leaving the conversation, and revisit or export the plans and conversations from their games. Adding a Stockfish-grounded Socratic chat beside the board plus SQLite-persisted saved plan branches and chat history (exported cleanly as PGN variations) completes the interactive Plan Coach while keeping every chess claim strictly verified by `AnalysisEngine` and `python-chess`.

## What Changes

- Add a side-by-side chat box (message history, text input, and send control) on the Play tab in `src/web_ui.html` backed by `POST /api/plan/chat` in `src/web_app.py`, aware of the current real board position, the active/latest checked plan, and its verified Stockfish + `python-chess` results.
- Persist per-game chat messages (user turns, coach turns, fallback badges, and position-change dividers) to SQLite (`chat_messages` via `CoachStore`) so auto-resuming on restart or loading any past game restores its visible conversation cleanly.
- Keep chat strictly Socratic by default: the coach helps the player talk through *why* they want to play a line and spot holes or missed threats WITHOUT telling them what move to play, withholding the better/best move from the chat prompt and blocking leaks in the verifier unless the player explicitly asks for the answer (or has already unlocked **Answer** for that position).
- Parse user chat messages deterministically for suggested moves or multi-ply lines (SAN/UCI) before calling `src/llm.py`:
  - If an unambiguous legal move or line is detected, run it through Phase 5's `check_plan()` (`AnalysisEngine`) first and ground the coach's reply strictly in those verified results.
  - If the user's wording is ambiguous or references an unclear/unparseable move, NEVER guess — ask the player to play the idea on the board in Plan mode.
- Clear the active LLM chat context whenever the real board position changes (human move, Stockfish reply, Undo, branch switch, New Game) while keeping prior messages visibly displayed (and persisted in `chat_messages`) above a position-change divider.
- Persist each checked plan to SQLite (`plan_branches` via `CoachStore`) anchored to `(game_id, branch_id, ply_index)` together with the player's optional note and verified verdict, allowing the player to reopen and replay any saved plan from the move history across restarts.
- Extend Play-tab PGN export (`_export_pgn()` and Copy/Download PGN) to include saved plans as standard PGN variations (`( ... )`) with `{ ... }` comments (and record leaf-anchored plans cleanly as PGN comments without corrupting mainline moves).
- Verify all chat replies against the deterministic verifier (with 1 retry + labeled fallback) and ensure no LLM ever moves pieces on the real board.

## Capabilities

### New Capabilities

- `plan-conversation`: Side-by-side Play-tab chat box persisted per game in SQLite (`chat_messages`), grounded in the live position and checked plan, Socratic non-spoiling coaching, deterministic move/line parsing routed through `AnalysisEngine` before LLM replies, ambiguity refusal ("play it on the board"), and position-change context resets with preserved visible history.
- `plan-branches`: SQLite-persisted storage of checked plans as branches anchored to `(game_id, branch_id, ply_index)` with player notes, UI reopening/inspection, and PGN export as standard variations with comments.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/plan_chat.py` (move/line extraction, ambiguity detection, `AnalysisEngine` grounding, prompt + verification + fallback), SQLite-backed `plan_branches` / `chat_messages` wiring and PGN variation serializer in `src/web_app.py`, new endpoint `POST /api/plan/chat` (and `plan_branches` + `chat_messages` included in `session.state()`).
- **Frontend**: `src/web_ui.html` Play tab chat UI beside the board, position-change separator, saved plan branch pills/reopener in move history, and updated PGN copy/export.
- **Tests**: New `src/test_plan_chat.py` and `src/test_plan_branches.py`, plus `src/test_web_app.py` and `src/test_web_ui.cjs` coverage.
- **Docs**: Update `README.md` with Plan chat, saved branches, and PGN variation export.
- **Out of Scope**: Multi-user accounts/auth, letting the LLM make moves on the real board, playable move-tree forks & visual board tools (Phase 8), and model fine-tuning.
