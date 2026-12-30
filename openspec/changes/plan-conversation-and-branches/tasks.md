# Tasks: Conversational Plan Chat and Saved Plan Branches

## 1. Deterministic Chat Move Parser and Grounded Chat Engine

- [ ] 1.1 Create `src/plan_chat.py` implementing `extract_chat_moves(board, text)` to classify user chat messages into conceptual follow-up (`none`), unambiguous legal move/line (`line`, up to 8 plies), illegal move (`illegal`), or ambiguous move proposal (`ambiguous`, including `python-chess` `AmbiguousMoveError` and vague piece/move references). Verify with unit tests in `src/test_plan_chat.py` covering SAN, UCI, multi-move lines, illegal moves, ambiguous moves, and non-move questions.
- [ ] 1.2 Implement `chat_about_plan()` in `src/plan_chat.py` that runs any extracted legal move/line through `check_plan()` (Stockfish + `python-chess`) before calling the LLM, returns a direct "play it on the board in Plan mode" response for ambiguous suggestions without guessing, withholds the better/best move from the chat prompt and blocks leaks in verification by default unless the player explicitly asks for the answer, grounds conceptual replies in the real position + active checked plan + current-position chat turns, retries once + falls back with `fallback: true`, and works with no LLM running. Verify with unit tests in `src/test_plan_chat.py` (including best-move non-leakage and explicit answer-request tests).

## 2. Session Branches, Context Lifecycle, and PGN Variation Export

- [ ] 2.1 Update `ChessCoachSession` in `src/web_app.py` to store checked plans in `self.plan_branches` (anchored to `ply_index` and `start_fen` with `note`, moves, and verified result), expose `plan_branches` in `state()`, trim/clear branches cleanly on `undo()` and `new_game()`, reset active LLM `chat_context` whenever the live position changes, and expose `POST /api/plan/chat` (rejecting stale `generation` or mismatched `fen`). Verify with unit tests in `src/test_plan_branches.py` and `src/test_web_app.py`.
- [ ] 2.2 Update `ChessCoachSession._export_pgn()` in `src/web_app.py` to export saved plan branches as standard PGN variations (`( ... )`) with sanitized `{ ... }` comments containing the player's note and verdict summary (handling both mid-game mainline nodes and current leaf positions cleanly without corrupting mainline moves). Verify round-trip parsing with `chess.pgn.read_game()` in `src/test_plan_branches.py`.

## 3. Play Tab Chat UI and Saved Branch Reopener

- [ ] 3.1 Add the side-by-side chat box (scrollable message log, text input, and send control) to the Play tab in `src/web_ui.html` wired to `POST /api/plan/chat`, displaying plain fallback indicators on fallback replies, inserting a visible position-change divider when the live board changes while preserving visible history, and never allowing chat responses to mutate the live board. Verify with `node src/test_web_ui.cjs`.
- [ ] 3.2 Render saved plan branch badges/entries alongside the Play move history in `src/web_ui.html` so clicking any saved plan reopens its note, move-by-move verdict, and preview/Show-me replay starting from its anchored position without touching the live game. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 4 Verification

- [ ] 4.1 Update `README.md` to cover Plan chat, Stockfish-checked move suggestions in chat, saved plan branches, and PGN export with variations and comments.
- [ ] 4.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`), verifying all existing and new tests pass with and without an LLM running, before stopping for final review.
