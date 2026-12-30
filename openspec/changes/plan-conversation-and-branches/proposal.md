# Proposal: Conversational Plan Chat and Saved Plan Branches

## Why

Once a player gets feedback on a plan in Phase 3, they want to talk back — ask follow-up questions ("What if I played X instead?", "Why does my bishop not defend that square?"), test alternative lines without leaving the conversation, and revisit or export the plans they explored during the game. Adding a Stockfish-grounded chat beside the board plus in-session saved plan branches exported as PGN variations completes the interactive Plan Coach while keeping every chess claim strictly verified by Stockfish and `python-chess`.

## What Changes

- Add a side-by-side chat box (message history, text input, and send control) on the Play tab in `src/web_ui.html` backed by `POST /api/plan/chat` in `src/web_app.py`, aware of the current real board position, the active/latest checked plan, and its verified Stockfish + `python-chess` results.
- Keep chat strictly Socratic by default: the coach helps the player talk through *why* they want to play a line and spot holes or missed threats in their reasoning WITHOUT telling them what move to play, withholding the better/best move from the chat prompt and blocking leaks in the verifier unless the player explicitly asks for the answer (or has already revealed Answer for that position).
- Parse user chat messages deterministically for suggested moves or multi-ply lines (SAN/UCI) before calling the LLM:
  - If an unambiguous legal move or line is detected, run it through the Phase 2 Stockfish plan checker (`check_plan()`) first and ground the coach's reply strictly in those verified results.
  - If the user's wording is ambiguous or references an unclear/unparseable move, NEVER guess — ask the player to play the idea on the board in Plan mode.
- Clear the active LLM chat context whenever the real board position changes (human move, Stockfish reply, Undo, New Game) while keeping prior messages visibly displayed in the chat history (separated by a position-change marker).
- Persist each checked plan in the session as a branch rooted at the ply/FEN where it started, together with the player's optional note and verified verdict, allowing the player to reopen and replay any saved plan from the move history.
- Extend Play-tab PGN export (`_export_pgn()` and Copy/Download PGN) to include saved plans as standard PGN variations (`( ... )`) annotated with comments (`{ ... }`) containing the player's note and verdict summary.
- Verify all chat replies against the deterministic verifier (with retry + labeled fallback) and ensure no LLM ever moves pieces on the real board.

## Capabilities

### New Capabilities

- `plan-conversation`: Side-by-side Play-tab chat box grounded in the live position and checked plan, Socratic non-spoiling coaching (never revealing the best move unless explicitly asked), deterministic move/line parsing routed through Stockfish before LLM replies, ambiguity refusal ("play it on the board"), and position-change context resets with preserved visible history.
- `plan-branches`: In-session storage of checked plans as branches anchored to their starting ply/position with player notes, UI reopening/inspection, and PGN export as standard variations with comments.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: New `src/plan_chat.py` (move/line extraction, ambiguity detection, Stockfish grounding, prompt + verification + fallback), session branch storage and PGN variation serializer in `src/web_app.py`, new endpoints (`POST /api/plan/chat`, `GET /api/plan/branches` or included in `session.state()`).
- **Frontend**: `src/web_ui.html` Play tab chat UI beside the board, position-change separator, saved plan branch pills/reopener in move history, and updated PGN copy/export.
- **Tests**: New `src/test_plan_chat.py` and `src/test_plan_branches.py`, plus `src/test_web_app.py` and `src/test_web_ui.cjs` coverage.
- **Docs**: Update `README.md` with Plan chat, saved branches, and PGN variation export.
- **Out of Scope**: Multi-user accounts/auth, letting the LLM make moves on the real board, Maia opponent, fine-tuning, and UI restyling. (Local SQLite durability across restarts is provided by `sqlite-persistence`.)
