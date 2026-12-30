# Tasks: Conversational Plan Chat and Saved Plan Branches

## 1. Deterministic Chat Move Parser and Grounded Chat Engine

- [ ] 1.1 Create `src/plan_chat.py` implementing `extract_chat_moves(board, text)` to classify user chat messages into conceptual follow-up (`none`), unambiguous legal move/line (`line`, 1–8 plies), illegal move (`illegal`), or ambiguous move proposal (`ambiguous`, including `chess.AmbiguousMoveError` and vague piece/move references). Verify with unit tests in `src/test_plan_chat.py`.
- [ ] 1.2 Implement `chat_about_plan()` in `src/plan_chat.py` that runs extracted legal moves/lines through `check_plan()` (`AnalysisEngine`) before calling `src/llm.chat()`, returns a direct `"play it on the board in Plan mode"` response for ambiguous suggestions without guessing, withholds the better/best move from the prompt and blocks leaks in verification by default unless the player explicitly asks for the answer, grounds conceptual replies in the real position + active checked plan + current-position chat turns, retries once + falls back with `fallback: true`, and works with no LLM running. Verify with `src/test_plan_chat.py`.

## 2. SQLite-Backed Branches, Chat Persistence, Context Lifecycle, and PGN Export

- [ ] 2.1 Wire `ChessCoachSession` in `src/web_app.py` to persist checked plans into `CoachStore` (`plan_branches`, anchored to `(game_id, branch_id, ply_index)`) and persist chat turns + position-change dividers into `CoachStore` (`chat_messages`), expose `plan_branches` and `chat_messages` in `state()` (restored cleanly on startup auto-resume and `POST /api/games/load`), trim future plans cleanly on `undo()`, reset active LLM `chat_context` on board changes, and expose `POST /api/plan/chat` (rejecting stale `generation` or mismatched `fen`). Verify with `src/test_plan_branches.py` and `src/test_web_app.py`.
- [ ] 2.2 Update `ChessCoachSession._export_pgn()` in `src/web_app.py` to export saved plan branches as standard PGN variations (`( ... )`) with sanitized `{ ... }` comments (and cleanly record leaf-anchored plans as leaf PGN comments without corrupting mainline moves). Verify round-trip parsing with `chess.pgn.read_game()` in `src/test_plan_branches.py`.

## 3. Play Tab Chat UI and Saved Branch Reopener

- [ ] 3.1 Add the side-by-side chat box (scrollable message log, text input, send control, and explicit reveal-answer helper) to `src/web_ui.html` wired to `POST /api/plan/chat`, displaying plain fallback indicators on fallback replies, restoring persisted chat history + dividers on reload/load, and never allowing chat replies to mutate the live board. Verify with `node src/test_web_ui.cjs`.
- [ ] 3.2 Render saved plan branch badges/entries alongside the Play move history in `src/web_ui.html` so clicking any saved plan reopens its note, move-by-move verdict, and preview/**Show me** replay starting from its anchored position without touching the live game. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 7 Verification

- [ ] 4.1 Update `README.md` to cover Plan chat, persisted chat history, Stockfish-checked move suggestions in chat, saved plan branches, and PGN export with variations and comments.
- [ ] 4.2 Run `python -B -m unittest discover -s src -q` and `node src/test_web_ui.cjs`, verifying all tests pass with and without an LLM running, before stopping for user review.
