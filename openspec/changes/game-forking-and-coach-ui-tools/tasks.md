# Tasks: Playable Move History Forking and Visual Coach UI Tools

## 1. SQLite-Backed Playable Move Tree and Nested PGN Export

- [ ] 1.1 Create `src/move_tree.py` implementing SQLite-persisted branch storage (`main` plus playable forks anchored at `(parent_id, fork_ply)` with labels and root move stacks via `CoachStore` `game_branches`), safe fork-scoped undo, branch switching, cascading branch deletion (cleaning up fork-anchored `plan_branches`), and nested PGN variation export with comments. Verify with `src/test_move_tree.py`.
- [ ] 1.2 Integrate `MoveTree` into `ChessCoachSession` in `src/web_app.py`, adding `POST /api/branch/fork`, `POST /api/branch/switch`, and `POST /api/branch/delete`, persisting branches and branch-switch chat dividers to SQLite, incrementing `generation`, resetting `chat_context`, and exposing branch metadata in `session.state()` (restored cleanly on startup auto-resume and `POST /api/games/load`). Verify with `src/test_web_app.py`.

## 2. Cross-Provider Tool Calling and Validated Coach UI Tools

- [ ] 2.1 Complete `tools` / `tool_calls` translation in `src/llm.py::chat()` across `ollama`, `openai`, and `anthropic` (compatible with reasoning and extended-thinking modes). Verify with fake-HTTP-server round-trip unit tests in `src/test_llm_provider.py`.
- [ ] 2.2 Create `src/coach_tools.py` defining schemas and deterministic `python-chess` validators for `highlight_squares`, `draw_arrows`, `show_line` (returning `line_frames`), and `open_fork`, plus Socratic non-leakage filtering (including strict top-3 destination-square filtering for Hints), mainline immutability checks, and deterministic offline fallback `ui_actions`. Verify with `src/test_coach_tools.py`.
- [ ] 2.3 Wire `src/coach_tools.py` into `POST /api/plan/chat`, `POST /api/plan/coach`, and `POST /api/hint` (persisting chat `ui_actions` in `chat_messages`), with a single follow-up turn if a model returns tool calls with empty prose. Verify with `src/test_plan_chat.py` and `src/test_socratic_hint.py`.

## 3. Play Tab Move Tree UI and Board Annotation Overlay

- [ ] 3.1 Update `src/web_ui.html` Play tab Move History to render mainline and fork branch pills, add **Fork from here** on any move, support switching between mainline and forks, and allow deleting sandbox forks. Verify with `node src/test_web_ui.cjs`.
- [ ] 3.2 Add `<svg id="annotLayer">` and square-highlight styling on `#boardFrame` in `src/web_ui.html` to auto-render `highlight_squares` and `draw_arrows` (respecting board flip, auto-clearing on move/branch change + manual clear), auto-animate `show_line` once on arrival (cancellable on any user interaction, with persistent step/replay controls in the message), and render click-to-open **"Try this fork"** buttons for `open_fork` wired to `POST /api/branch/fork`. Verify with `node src/test_web_ui.cjs`.

## 4. Documentation and Phase 8 Verification

- [ ] 4.1 Update `README.md` to document Playable Move Tree Forking and Coach Visual UI Tools.
- [ ] 4.2 Run `python -B -m unittest discover -s src -q` and `node src/test_web_ui.cjs` and confirm all Phase 1–8 tests pass cleanly before stopping for user review.
