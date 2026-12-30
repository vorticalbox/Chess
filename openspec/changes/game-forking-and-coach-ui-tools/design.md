# Design: Playable Move History Forking and Visual Coach UI Tools

## Context

See `proposal.md` for motivation. Through Phases 1–4, `ChessCoachSession` manages a single linear `self.board` + `self.history` plus read-only `self.plan_branches`, and `src/web_ui.html` renders `#movesList` as a linear table with `#slideLayer` and `#fxLayer` overlays on top of `#board`. To support *"let's try both ideas"* teaching and visual board demonstrations without adding a web framework or third-party SDKs, we introduce an in-memory playable branch tree (`src/move_tree.py`) and a validated tool/action layer (`src/coach_tools.py`).

## Goals / Non-Goals

**Goals:**
- Let the user (or the coach via `open_fork`) branch off any ply into a fully playable fork against Stockfish while keeping the mainline and sibling forks untouched.
- Support visual board teaching (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) uniformly across Ollama, OpenAI, and Anthropic using stdlib `urllib.request`.
- Enforce the same strict `python-chess` legality and Socratic non-leakage rules on tool calls as on text prose.
- Keep `#boardFrame` rendering pure HTML/SVG with a lightweight `<svg id="annotLayer">` overlay matching existing `sqToGridPos()` coordinates.

**Non-Goals:**
- Multi-user accounts or remote sync (local SQLite persistence of forks is provided by `sqlite-persistence`).
- Full chess GUI arrows editor for arbitrary user right-click drawing (can be added later; here arrows/highlights are driven by coach `ui_actions` and clear on move/position change or button click).
- Allowing any tool to mutate the mainline game state.

## Decisions

### 1. In-memory Playable Move Tree (`src/move_tree.py`)
- **Decision**: Model the game as a dictionary of named branches inside `ChessCoachSession`:
  - `"main"`: the primary game branch (`id="main"`, `parent_id=None`, `fork_ply=0`, `label="Mainline"`, `start_fen=START_FEN`, `history=[]`, `board=chess.Board()`).
  - Forked branches (`id="fork-1"`, `parent_id`, `fork_ply`, `label`, `start_fen`, `root_move_stack_uci`, `history=[]`, `board=chess.Board(...)`):
    - Each fork stores a snapshot copy of the board at `(parent_id, fork_ply)` (with its full move stack up to `fork_ply` so `last_move` and repetition checks stay accurate) plus its own subsequent `history` entries.
    - `self.active_branch_id` selects which branch `self.board` and `self.history` currently point to (keeping existing `ChessCoachSession` methods like `play_human_move()`, `undo()`, `coach_ply()`, `check_plan()` working seamlessly on whichever branch is active!).
- **Alternative considered**: Rewriting `ChessCoachSession` around a fine-grained per-ply DAG node pointer. Rejected because a branch-table model wrapping the existing `board` + `history` list keeps the diff small, avoids rewriting all Phase 1–4 tests, supports nested forks (a fork whose `parent_id` is another fork), and maps directly to `chess.pgn.GameNode.add_variation()` on export!
- **Generation & context safety**: Every `fork()`, `switch_branch()`, and `delete_branch()` increments `self.generation` and resets `self.chat_context` (while the UI preserves visible chat history above a branch-switch divider).
- **Undo boundary**: Inside a fork (`active_branch_id != "main"`), `undo()` pops moves only from the fork's own post-fork history and stops at `fork_ply` so undoing in a sandbox fork never accidentally rewinds the mainline.

### 2. Cross-Provider Tool-Calling Translation (`src/preflight.py`)
- **Decision**: Extend `local("chat", payload)` to accept an optional `tools` list in standard JSON-schema tool format (`[{"name", "description", "parameters"}]`):
  - **Ollama (`/api/chat`)**: Pass `tools: [{"type": "function", "function": {...}}]` and normalize `resp["message"].get("tool_calls", [])` -> `[{"name": ..., "arguments": ...}]`.
  - **OpenAI (`/v1/chat/completions`)**: Pass `tools: [{"type": "function", "function": {...}}]` and normalize `choices[0].message.tool_calls` (parsing JSON string `function.arguments` safely) -> `[{"name": ..., "arguments": ...}]`.
  - **Anthropic (`/v1/messages`)**: Pass `tools: [{"name", "description", "input_schema": parameters}]` and extract `content[]` blocks with `type == "tool_use"` -> `[{"name": b["name"], "arguments": b["input"]}]` while collecting `type == "text"` blocks into `message.content`.
- **Single-pass vs multi-turn tool loop**: Because these four tools are *UI display/fork actions* rather than data-lookup tools (Stockfish and `python-chess` facts are already computed and supplied in the prompt!), a single model turn can return both the coaching text AND the `tool_calls` (or if a provider returns only `tool_calls` with empty text, run one follow-up turn returning `"Displayed on board"` so the coach still provides concise prose). This keeps latency and complexity low and avoids runaway tool loops.

### 3. Deterministic Tool Validation & Socratic Filter (`src/coach_tools.py`)
- Define 4 validated tools:
  1. `highlight_squares`: `{ "squares": ["h3", "g4"], "role": "threat" | "focus" | "vulnerable" }`
     - Validate every square is in `chess.SQUARE_NAMES`.
  2. `draw_arrows`: `{ "arrows": [{"from": "h3", "to": "g4", "role": "threat" | "idea"}] }`
     - Validate both squares are in `chess.SQUARE_NAMES` and `from != to`.
  3. `show_line`: `{ "moves": ["Qxf1+", "Kh2", "Ng4+", "hxg4"], "label": "What happens after Ng4+" }`
     - Parse each move sequentially on a copy of the active board (accepting SAN or UCI); reject the entire action if any move is illegal, cap at 8 plies, and return prebuilt `frames = line_frames(...)` so the frontend never parses SAN or chess rules.
  4. `open_fork`: `{ "label": "Try Na5", "seed_moves": ["Na5"] }`
     - Validate `seed_moves` (optional, max 4 plies) are legal on a copy of the active board AND were explicitly mentioned by the player (never a hidden engine recommendation when `allow_answer=False`).
     - In the UI, `open_fork` renders a one-click **"Try this fork: <label>"** action button (or opens a sandbox fork cleanly without modifying the mainline) so the player stays in control of switching the board!
- **Socratic filter (`allow_answer=False`)**:
  - Collect hidden best-move attributes `(best_from, best_to, best_san, best_uci)` from the active position/plan (and top-3 moves for Hints).
  - Drop any `draw_arrows` matching `(best_from, best_to)` or targeting `best_to` from a player piece.
  - Drop any `highlight_squares` targeting `best_to` when it is not an opponent threat/occupied-enemy square.
  - Drop any `show_line` whose first move matches a hidden best move (unless the player themselves proposed that move in chat!).
  - Drop any `open_fork` whose `seed_moves` introduces an unmentioned hidden best move.

### 4. Frontend SVG Annotation Layer and Move Tree UI (`src/web_ui.html`)
- Add `<svg id="annotLayer" viewBox="0 0 800 800">` positioned over `#board` (pointer-events: none) so arrows render crisp at any board size and flip automatically using `sqToGridPos()`.
- Highlighted squares get subtle CSS classes (`annot-threat`, `annot-focus`, `annot-vulnerable`) on `.sq` elements, cleared automatically when the player moves, switches branches, or clicks a **"Clear board marks"** button.
- `show_line` actions attach clickable replay chips + **"Play on board"** animation directly inside the chat message (reusing Phase 2's `previewState` + `animatePieceGlide`).
- `#movesList` gains a compact branch selector bar (`Mainline` + fork pills with close/delete `×`) and a **"Fork here"** button on the selected/hovered move so branching takes one click.

## Risks / Trade-offs

- **[Not all local Ollama / OpenAI-compatible models emit native `tool_calls` reliably]** → Because `ui_actions` are additive visual enhancements on top of verified prose, if a model returns no tool calls (or returns malformed tool arguments), the backend logs it, drops invalid tool calls cleanly, and still attaches deterministic fallback highlights/frames from verified Stockfish facts.
- **[Visual clutter from lingering arrows/highlights]** → Auto-clear `annotLayer` whenever the board position changes, a new chat reply arrives, or the user clicks **Clear marks**, and cap displayed arrows per reply (e.g. max 3 arrows, max 4 highlighted squares).
- **[Fork proliferation in long teaching sessions]** → Cap active forks per game (e.g. 20 forks) and allow deleting any sandbox fork cleanly.
