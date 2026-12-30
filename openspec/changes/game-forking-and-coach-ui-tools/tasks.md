# Tasks: Playable Move History Forking and Visual Coach UI Tools

## 1. Playable Move Tree Backend and PGN Tree Export

- [ ] 1.1 Create `src/move_tree.py` implementing in-memory branch storage (`main` plus playable forks anchored at `(parent_id, fork_ply)` with labels and board snapshots), safe fork-scoped undo, branch switching, branch deletion, and nested PGN variation export with comments. Verify with unit tests in `src/test_move_tree.py` covering multi-fork isolation, nested forks, undo boundary, and `chess.pgn.read_game()` round-trip parsing.
- [ ] 1.2 Integrate `MoveTree` into `ChessCoachSession` in `src/web_app.py`, adding `POST /api/branch/fork`, `POST /api/branch/switch`, and `POST /api/branch/delete`, incrementing `generation` and resetting `chat_context` on branch transitions, and exposing active branch metadata + branch list in `session.state()`. Verify with endpoint tests in `src/test_web_app.py`.

## 2. Cross-Provider Tool Calling and Validated Coach UI Tools

- [ ] 2.1 Extend `src/preflight.py::local("chat", payload)` to translate optional `tools` schemas and normalize returned `tool_calls` across `ollama`, `openai`, and `anthropic` without third-party SDKs. Verify with fake-HTTP-server unit tests in `src/test_llm_provider.py` covering tool-call round-trips for all three providers.
- [ ] 2.2 Create `src/coach_tools.py` defining schemas and deterministic `python-chess` validators for `highlight_squares`, `draw_arrows`, `show_line` (returning `line_frames`), and `open_fork`, plus Socratic non-leakage filtering (`allow_answer=False`), mainline immutability checks, and deterministic fallback `ui_actions` when no LLM or tool calls are available. Verify with unit tests in `src/test_coach_tools.py` covering illegal move rejection, Socratic best-move leak stripping, and offline fallback highlights.
- [ ] 2.3 Wire `src/coach_tools.py` into `POST /api/plan/chat` (and `POST /api/plan/coach`) so validated `ui_actions` are returned alongside coach text (with a single follow-up turn if a model returns tool calls with empty prose). Verify with unit tests in `src/test_plan_chat.py`.

## 3. Play Tab Move Tree UI and Board Annotation Overlay

- [ ] 3.1 Update `src/web_ui.html` Play tab Move History to render the mainline and fork branch pills, add **Fork from here** on any move, support switching between mainline and forks (inserting a chat divider and clearing stale previews), and allow deleting sandbox forks. Verify with `node src/test_web_ui.cjs`.
- [ ] 3.2 Add the `<svg id="annotLayer">` overlay and square-highlight styling on `#boardFrame` in `src/web_ui.html` to render `highlight_squares` and `draw_arrows` (respecting board flip, with auto-clear on move/branch change + manual clear), render `show_line` replay controls inside chat replies, and wire `open_fork` action buttons to `POST /api/branch/fork`. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 5 Verification

- [ ] 4.1 Update `README.md` to document Playable Move Tree Forking (trying multiple ideas side by side) and Coach Visual UI Tools (board highlights, arrows, preview lines, and coach-suggested forks).
- [ ] 4.2 Run the full Python test suite (`python -B -m unittest discover -s src -q`) and JS UI tests (`node src/test_web_ui.cjs`) and confirm all 5 phases validate cleanly before stopping for user review.
