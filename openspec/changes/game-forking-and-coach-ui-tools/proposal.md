# Proposal: Playable Move History Forking and Visual Coach UI Tools

## Why

A great chess teacher does not just describe lines in prose — when a student is torn between two ideas, the teacher says *"okay, let's try both of them"* by branching from the position, playing each idea out, and pointing directly at squares, threats, and lines on the board. Adding SQLite-persisted interactive game forking in the Play move history and validated visual UI tools for the coach LLM turns the app into a hands-on interactive chess classroom while preserving strict `python-chess` + Stockfish grounding and Socratic non-spoiling rules.

## What Changes

- Upgrade the Play tab **Move History** into an interactive, SQLite-persisted playable move tree (`src/move_tree.py` backed by `CoachStore` `game_branches`) supporting **Fork from here** at any ply (creating labeled sandbox branches such as `"Try Na5"` vs `"Try Bd3"`), switching freely between the mainline and any fork without losing earlier lines, playing against `OpponentEngine` or planning inside any fork, and exporting the full nested move tree (mainline + playable forks + plans anchored inside either mainline or forks) to valid PGN variations.
- Complete unified tool-calling support across `ollama`, `openai`, and `anthropic` inside `src/llm.py` (stdlib HTTP only, zero third-party SDKs, compatible with Phase 2's reasoning/thinking modes) so the coach LLM can return structured UI demonstration actions alongside its message.
- Expose four deterministic, `python-chess`-validated visual UI tools (`src/coach_tools.py`):
  - `highlight_squares`: auto-render square highlights on the board (e.g. hanging pieces, key squares, punishing piece) — also available for non-leaking threat highlights on Play **Hints**.
  - `draw_arrows`: auto-render SVG arrows on the board (e.g. attack lines, diagonals, pins, threats).
  - `show_line`: auto-animate a validated legal move sequence once on the preview board when the coach reply arrives (with step/replay/return controls attached to the chat message, cleanly cancellable by any user board interaction, never mutating the live game).
  - `open_fork`: render a one-click **"Try this fork: <label>"** button in the chat message so the user explicitly chooses when to switch the board into a labeled sandbox fork from the current position.
- Enforce deterministic validation and Socratic non-leakage on all tool calls: illegal moves/squares are rejected by `python-chess`, mainline state can never be mutated by a tool, and while `allow_answer=False`, tools cannot reveal or point to hidden best moves (or any top-3 destination square in Hints).
- Ensure graceful degradation when a model does not support tool calling or no LLM is running (deterministic highlights/arrows/replay actions from verified engine facts).

## Capabilities

### New Capabilities

- `playable-move-tree`: Interactive SQLite-persisted Play-tab move history tree with forking from any ply, playing out multiple alternative lines, switching between mainline and forks, cascading cleanup of fork-anchored plans on delete, and nested PGN tree export.
- `coach-ui-tools`: Cross-provider (`ollama`, `openai`, `anthropic`) validated visual board tools (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) with SVG board overlay rendering, immediate highlights/arrows + auto-animated `show_line` + click-to-open `open_fork`, Socratic non-leakage guards, and mainline immutability.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: `src/llm.py` (unified `tools` / `tool_calls` across `ollama`, `openai`, and `anthropic`), new `src/move_tree.py` (SQLite-backed playable branch/fork state + nested PGN tree exporter), new `src/coach_tools.py` (tool schemas, `python-chess` validation, Socratic leak filter, offline deterministic `ui_actions`), new routes in `src/web_app.py` (`POST /api/branch/fork`, `POST /api/branch/switch`, `POST /api/branch/delete`), and tool-enabled `POST /api/plan/chat`, `POST /api/plan/coach`, and `POST /api/hint` responses.
- **Frontend**: `src/web_ui.html` interactive branching Move History panel, SVG board annotation layer (`#annotLayer`), auto-rendered highlights/arrows + auto-animated `show_line` with replay controls, and one-click `open_fork` buttons.
- **Tests**: New `src/test_move_tree.py`, `src/test_coach_tools.py`, expanded `src/test_llm_provider.py` (tool-call round-trips across all 3 providers), `src/test_web_app.py`, and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with Move Tree Forking and Coach Board Demonstration Tools.
- **Out of Scope**: Multi-user accounts/auth, letting the LLM commit real moves on the mainline, Maia opponent, and model fine-tuning.
