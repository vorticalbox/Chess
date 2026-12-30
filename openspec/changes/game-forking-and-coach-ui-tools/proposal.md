# Proposal: Playable Move History Forking and Visual Coach UI Tools

## Why

A great chess teacher does not just describe lines in prose — when a student is torn between two ideas, the teacher says *"okay, let's try both of them"* by branching from the position, playing each idea out, and pointing directly at squares, threats, and lines on the board. Adding interactive game forking in the Play move history and validated visual UI tools for the coach LLM turns Chess Coach Studio from a text-only explainer into a hands-on interactive chess classroom while preserving strict `python-chess` + Stockfish grounding and Socratic non-spoiling rules.

## What Changes

- Upgrade the Play tab **Move History** into an interactive, playable move tree supporting **Fork from here** at any ply (creating labeled sandbox branches such as `"Try Na5"` vs `"Try Bd3"`), switching freely between the mainline and any fork without losing earlier lines, playing against Stockfish or planning inside any fork, and exporting the full move tree (mainline + forks + saved plans) to valid PGN variations.
- Add unified tool-calling support across `ollama`, `openai`, and `anthropic` inside `src/preflight.py` (using stdlib HTTP only, zero new dependencies) so the coach LLM can return structured UI demonstration actions alongside its message.
- Expose a small set of deterministic, `python-chess`-validated visual UI tools to the coach:
  - `highlight_squares`: highlight squares on the board (e.g. hanging pieces, key squares, punishing piece).
  - `draw_arrows`: render SVG arrows on the board (e.g. attack lines, diagonals, pins, threats).
  - `show_line`: step/animate a validated legal move sequence on the preview board with replay controls without mutating the active game.
  - `open_fork`: create or switch to a labeled playable fork from the current position (e.g. when the user compares two ideas and the coach says *"let's try them"*) so the user can play each idea out themselves.
- Enforce deterministic validation and Socratic non-leakage on all tool calls: illegal moves/squares are rejected by `python-chess`, mainline state can never be mutated by a tool, and while `allow_answer=False`, tools cannot reveal or point to the hidden best move.
- Ensure graceful degradation when a model does not support tool calling or no LLM is running (deterministic highlight/replay actions from verified engine facts).

## Capabilities

### New Capabilities

- `playable-move-tree`: Interactive Play-tab move history tree with forking from any ply, playing out multiple alternative lines, switching between mainline and forks, and PGN tree export.
- `coach-ui-tools`: Cross-provider (`ollama`, `openai`, `anthropic`) validated visual board tools (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) with SVG board overlay rendering, Socratic non-leakage guards, and mainline immutability.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: `src/preflight.py` (unified `tools` / `tool_calls` translation for `ollama`, `openai`, and `anthropic`), new `src/move_tree.py` (playable branch/fork state + PGN tree exporter), new `src/coach_tools.py` (tool schemas, `python-chess`/Stockfish validation, Socratic leak filter), new routes in `src/web_app.py` (`POST /api/branch/fork`, `POST /api/branch/switch`, `POST /api/branch/delete`), and tool-enabled `POST /api/plan/chat` responses.
- **Frontend**: `src/web_ui.html` interactive branching Move History panel (fork button, branch tabs/pills, return-to-mainline indicator), SVG board annotation layer (highlighted squares + arrows), and coach-triggered `show_line` / `open_fork` UI handlers.
- **Tests**: New `src/test_move_tree.py`, `src/test_coach_tools.py`, expanded `src/test_llm_provider.py` (tool-call round-trips across all 3 providers), and `src/test_web_ui.cjs`.
- **Docs**: Update `README.md` with Move Tree Forking and Coach Board Demonstration Tools.
- **Out of Scope**: Multi-user accounts/auth, letting the LLM commit real moves on the mainline, Maia opponent, fine-tuning, and UI restyling. (Local SQLite durability across restarts is provided by `sqlite-persistence`.)
