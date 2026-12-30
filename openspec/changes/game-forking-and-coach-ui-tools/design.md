# Design: Playable Move History Forking and Visual Coach UI Tools

## Context

See `proposal.md` for motivation. This is Phase 8 of the greenfield chess teaching system. From Phases 1–7 we have `src/engine.py`, `src/llm.py`, `src/storage.py` (`game_branches` and `plan_branches` with cascading `(game_id, branch_id)` FK), `ChessCoachSession` in `src/web_app.py`, and `#boardFrame` with `#board`, `#slideLayer`, `#fxLayer`, `previewState`, `sqToGridPos()`, and `animatePieceGlide()` in `src/web_ui.html`.

## Goals / Non-Goals

**Goals:**
- Let the user (or the coach via a one-click `open_fork` button) branch off any ply into a SQLite-persisted playable fork against `OpponentEngine` while keeping the mainline and sibling forks untouched.
- Support visual board teaching (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) uniformly across Ollama, OpenAI, and Anthropic via `src/llm.py`.
- Auto-render `highlight_squares`/`draw_arrows` immediately AND auto-animate `show_line` once on reply arrival (with replay/step controls and instant user-interrupt cancellation), while requiring a click on `open_fork` so the user stays in control of switching branches.
- Enforce the same strict `python-chess` legality and Socratic non-leakage rules on tool calls as on text prose.

**Non-Goals:**
- Freehand right-click arrow drawing editor for arbitrary user annotations.
- Allowing any tool to mutate the mainline game state.

## Decisions

### 1. SQLite-Backed Playable Move Tree (`src/move_tree.py`)
- Model each game as a table of named branches persisted in `CoachStore` (`game_branches`):
  - `"main"`: primary game branch (`id="main"`, `parent_id=None`, `fork_ply=0`, `label="Mainline"`, `start_fen=START_FEN`, `root_moves_uci=[]`, `history=[]`, `board=chess.Board()`).
  - Forked branches (`id="fork-1"`, `parent_id`, `fork_ply`, `label`, `start_fen`, `root_moves_uci`, `history=[]`, `board=chess.Board(...)`):
    - Stores the move stack up to `fork_ply` (`root_moves_uci`) so `last_move` and repetition checks stay accurate after reload, plus its own subsequent `history`.
    - `self.active_branch_id` selects which branch `self.board` and `self.history` currently point to, so `play_human_move()`, `undo()`, `check_plan()`, `hint()`, and `chat()` work seamlessly inside any fork.
- **Generation & context safety**: Every `fork()`, `switch_branch()`, and `delete_branch()` persists to SQLite, increments `self.generation`, clears `self.chat_context`, and persists a branch-switch divider in `chat_messages`.
- **Undo boundary**: Inside a fork (`active_branch_id != "main"`), `undo()` pops moves only from the fork's post-fork history and stops at `fork_ply` so undoing in a sandbox fork never rewinds the mainline.
- **Nested PGN export**: Walk branches top-down from `"main"`, attaching each playable fork at its `(parent_id, fork_ply)` node via `add_variation()` with its label comment, and attaching `plan_branches` at their `(branch_id, ply_index)` node (using leaf comments if no move follows on that branch). Deleting a fork cascades cleanly to its fork-anchored `plan_branches` in SQLite.

### 2. Cross-Provider Tool-Calling Translation (`src/llm.py`)
- Extend `src/llm.chat(..., tools=...)` to accept standard tool definitions `[{"name", "description", "parameters"}]`:
  - **Ollama (`/api/chat`)**: Pass `tools: [{"type": "function", "function": {...}}]` and normalize `resp["message"].get("tool_calls", [])` -> `[{"name": ..., "arguments": ...}]`.
  - **OpenAI (`/v1/chat/completions`)**: Pass `tools: [{"type": "function", "function": {...}}]` and normalize `choices[0].message.tool_calls` (safely JSON-parsing `function.arguments`) -> `[{"name": ..., "arguments": ...}]`.
  - **Anthropic (`/v1/messages`)**: Pass `tools: [{"name", "description", "input_schema": parameters}]` (with default auto `tool_choice`, which is fully compatible with Anthropic extended thinking too!) and extract `type == "tool_use"` blocks -> `[{"name": b["name"], "arguments": b["input"]}]` alongside `type == "text"` blocks.
- **Single-pass with optional prose follow-up**: Because these four tools are UI actions (all Stockfish facts are already in the prompt), a single turn normally returns both prose and `tool_calls`; if a model returns `tool_calls` with empty prose, run at most one short follow-up turn returning `"Displayed on board"` so the coach still provides concise text.

### 3. Deterministic Tool Validation & Socratic Filter (`src/coach_tools.py`)
- Define 4 validated tools:
  1. `highlight_squares`: `{"squares": ["h3", "g4"], "role": "threat" | "focus" | "vulnerable"}` (validate every square in `chess.SQUARE_NAMES`, cap at 4 squares).
  2. `draw_arrows`: `{"arrows": [{"from": "h3", "to": "g4", "role": "threat" | "idea"}]}` (validate valid squares and `from != to`, cap at 3 arrows).
  3. `show_line`: `{"moves": ["Qxf1+", "Kh2", "Ng4+", "hxg4"], "label": "What happens after Ng4+"}` (parse sequentially via `python-chess` on a board copy, cap at 8 plies, reject entire action if any move is illegal, attach prebuilt `frames = line_frames(...)`).
  4. `open_fork`: `{"label": "Try Na5", "seed_moves": ["Na5"]}` (validate optional `seed_moves` up to 4 plies are legal on a board copy and were explicitly mentioned by the player when `allow_answer=False`; never auto-switches the board — renders a one-click **"Try this fork: <label>"** button in chat).
- **Socratic filter (`allow_answer=False`)**:
  - For Plan Chat / Plan Nudge & Pointer: drop any `draw_arrows` matching `(best_from, best_to)` or pointing from a player piece to `best_to`, drop any `highlight_squares` targeting `best_to` unless it's an opponent threat/punishing square already disclosed at Pointer level, drop any `show_line` starting with a hidden best move (unless proposed by the player), and drop any `open_fork` introducing an unmentioned hidden best move.
  - For Socratic **Hints**: enforce Phase 6's strict ban — drop any `highlight_squares` or `draw_arrows` referencing ANY top-3 destination square or player candidate origin square (so only pure opponent-piece threat marks such as highlighting an attacking enemy queen/bishop on non-destination squares are permitted).

### 4. Frontend SVG Annotation Layer, Auto-Animation, and Move Tree UI (`src/web_ui.html`)
- Add `<svg id="annotLayer" viewBox="0 0 800 800">` positioned over `#board` (`pointer-events: none`) using `sqToGridPos()` so arrows/highlights flip cleanly with board orientation and clear automatically on move, branch switch, new reply, or **"Clear marks"**.
- When a coach reply contains validated `ui_actions`:
  - `highlight_squares` and `draw_arrows` apply **immediately** to `#annotLayer` / `.sq`.
  - `show_line` **auto-animates once** on `previewState` using `animatePieceGlide` (cancellable immediately if the user clicks the board or starts planning/moving, returning to the active position afterward) AND renders persistent clickable step / **"Replay on board"** controls inside the chat message.
  - `open_fork` renders a one-click **"Try this fork: <label>"** action button inside the chat message wired to `POST /api/branch/fork` (never switching branches behind the user's back).
- `#movesList` gains a compact branch selector bar (`Mainline` + fork pills with delete `×`) and a **"Fork from here"** button on any move.

## Risks / Trade-offs

- **[Auto-animating `show_line` interrupting the user if they start moving immediately]** → Assign a monotonic animation token to every `show_line` playback; any pointerdown on `#board`, clicking **Plan**, Undo, or switching branches immediately cancels the animation and clears `previewState`.
- **[Models without native `tool_calls` support]** → Invalid/missing tool calls degrade cleanly to deterministic `ui_actions` built from verified Stockfish facts (e.g. punishing-piece highlights + refutation `show_line` frames).
- **[Fork proliferation]** → Cap active forks per game at 20 and allow one-click deletion of sandbox forks.
