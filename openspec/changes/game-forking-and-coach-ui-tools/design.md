# Design: Playable Move History Forking and Visual Coach UI Tools

## Context

This is Phase 8 of the greenfield Go + Laravel Go chess teaching system. From Phases 1–7 we have the Go engine abstraction, `CoachLLM` (`go.laravel.com/ai` wrapper), `CoachStore` (`game_branches` and `plan_branches` with cascading `(game_id, branch_id)` FK), `ChessCoachSession`, and the Inertia + React + TypeScript SVG board with preview-board state, coordinate projection, and piece-glide animation.

## Goals / Non-Goals

**Goals:**
- Let the user (or the coach via a one-click `open_fork` button) branch off any ply into a SQLite-persisted playable fork against `OpponentEngine` while keeping the mainline and sibling forks untouched.
- Support visual board teaching (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) uniformly across Ollama, OpenAI, and Anthropic via `CoachLLM` (`go.laravel.com/ai`).
- Auto-render `highlight_squares`/`draw_arrows` immediately AND auto-animate `show_line` once on reply arrival (with replay/step controls and instant user-interrupt cancellation), while requiring a click on `open_fork` so the user stays in control of switching branches.
- Enforce the same strict `corentings/chess/v3` legality and Socratic non-leakage rules on tool calls as on text prose.

**Non-Goals:**
- Freehand right-click arrow drawing editor for arbitrary user annotations.
- Allowing any tool to mutate the mainline game state.

## Decisions

### 1. SQLite-Backed Playable Move Tree (`MoveTree`)
- Model each game as a table of named branches persisted in `CoachStore` (`game_branches`):
  - `"main"`: primary game branch (`id="main"`, `parentID=nil`, `forkPly=0`, `label="Mainline"`, `startFEN=StartFEN`, `rootMovesUCI=[]`, `history=[]`, active `chess.Position`).
  - Forked branches (`id="fork-1"`, `parentID`, `forkPly`, `label`, `startFEN`, `rootMovesUCI`, `history=[]`, active `chess.Position`):
    - Stores the move stack up to `forkPly` (`rootMovesUCI`) so `last_move` and repetition checks stay accurate after reload, plus its own subsequent `history`.
    - `activeBranchID` selects which branch the session's active board and history currently point to, so `PlayHumanMove()`, `Undo()`, `CheckPlan()`, `Hint()`, and `Chat()` work seamlessly inside any fork.
- **Generation & context safety**: Every `Fork()`, `SwitchBranch()`, and `DeleteBranch()` persists to SQLite, increments `generation`, clears `chatContext`, and persists a branch-switch divider in `chat_messages`.
- `POST /api/branch/fork` accepts `{ generation, ply_index, label, seed_moves? }`. `POST /api/branch/switch` accepts `{ generation, branch_id }`. `POST /api/branch/delete` accepts `{ generation, branch_id }`.
- Completing, resigning, or drawing a sandbox fork MUST NOT update adaptive Elo. Only completed `'main'` games update `estimated_elo`.
- Cap active forks at 20 per game.
- **Undo boundary**: Inside a fork (`activeBranchID != "main"`), `Undo()` pops moves only from the fork's post-fork history and stops at `forkPly` so undoing in a sandbox fork never rewinds the mainline.
- **Nested PGN export**: Walk branches top-down from `"main"`, attaching each playable fork at its `(parent_id, fork_ply)` node as a nested PGN variation with its label comment, and attaching `plan_branches` at their `(branch_id, ply_index)` node (using leaf comments if no move follows on that branch). Deleting a fork cascades cleanly to its fork-anchored `plan_branches` in SQLite.

### 2. Cross-Provider Tool-Calling via `CoachLLM` (`go.laravel.com/ai`)
- Extend `CoachLLM.Chat()` to accept typed Go tool definitions (`ToolDef{Name, Description, Parameters}`) and delegate provider wire encoding/decoding through `go.laravel.com/ai` across `ollama`, `openai`, and `anthropic` (compatible with reasoning and Anthropic extended-thinking modes), normalizing returned tool calls into `[]ToolCall{Name, Arguments}` alongside any text `Content`.
- **Single-pass with optional prose follow-up**: Because these four tools are UI actions (all Stockfish facts are already in the prompt), a single turn normally returns both prose and `ToolCalls`; if a model returns `ToolCalls` with empty prose, run at most one short follow-up turn returning `"Displayed on board"` so the coach still provides concise text.

### 3. Deterministic Tool Validation & Socratic Filter
- Define 4 validated tools:
  1. `highlight_squares`: `{"squares": ["h3", "g4"], "role": "threat" | "focus" | "vulnerable"}` (validate every square `a1`–`h8`, cap at 4 squares).
  2. `draw_arrows`: `{"arrows": [{"from": "h3", "to": "g4", "role": "threat" | "idea"}]}` (validate valid squares and `from != to`, cap at 3 arrows).
  3. `show_line`: `{"moves": ["Qxf1+", "Kh2", "Ng4+", "hxg4"], "label": "What happens after Ng4+"}` (parse sequentially via `corentings/chess/v3` on a cloned board copy, cap at 8 plies, reject entire action if any move is illegal, attach prebuilt `frames = LineFrames(...)`).
  4. `open_fork`: `{"label": "Try Na5", "seed_moves": ["Na5"]}` (validate optional `seed_moves` up to 4 plies are legal on a cloned board copy and were explicitly mentioned by the player when `allowAnswer=false`; never auto-switches the board — renders a one-click **"Try this fork: <label>"** button in chat).
- **Socratic filter (`allowAnswer=false`)**:
  - For Plan Chat / Plan Nudge & Pointer: drop any `draw_arrows` matching `(best_from, best_to)` or pointing from a player piece to `best_to`, drop any `highlight_squares` targeting `best_to` unless it's an opponent threat/punishing square already disclosed at Pointer level, drop any `show_line` starting with a hidden best move (unless proposed by the player), and drop any `open_fork` introducing an unmentioned hidden best move.
  - For Socratic **Hints**: enforce Phase 6's strict ban — drop any `highlight_squares` or `draw_arrows` referencing ANY top-3 destination square or player candidate origin square (so only pure opponent-piece threat marks such as highlighting an attacking enemy queen/bishop on non-destination squares are permitted).

### 4. Frontend SVG Annotation Overlay, Auto-Animation, and Move Tree UI
- Add an SVG annotation overlay (`viewBox="0 0 800 800"`, `pointer-events: none`) aligned over the board using the shared coordinate projection so arrows/highlights flip cleanly with board orientation and clear automatically on move, branch switch, new reply, or **"Clear marks"**.
- When a coach reply contains validated `ui_actions`:
  - `highlight_squares` and `draw_arrows` apply **immediately** to the annotation overlay and board squares.
  - `show_line` **auto-animates once** on the preview board using piece-glide animation (cancellable immediately if the user clicks the board or starts planning/moving, returning to the active position afterward) AND renders persistent clickable step / **"Replay on board"** controls inside the chat message.
  - `open_fork` renders a one-click **"Try this fork: <label>"** action button inside the chat message wired to `POST /api/branch/fork` (never switching branches behind the user's back).
- Per `openspec/ui-design.md`, the horizontal Top Move Strip marks plies with existing forks (`⑂`), clicking any move previews that ply and opens an anchored **Move & Fork Popover** (**Fork from here** with optional label, clickable existing forks at that ply with delete `×`, saved plans at that ply, and **Back to live**), and entering a fork switches the strip into the single-row **Forked Breadcrumb** view (muted mainline prefix → `⑂ Fork: <label>` chip + switcher + **Return to Mainline** → post-fork moves) paired with an indigo `"SANDBOX FORK — NOT MAIN GAME"` board banner.

## Risks / Trade-offs

- **[Auto-animating `show_line` interrupting the user if they start moving immediately]** → Assign a monotonic animation token to every `show_line` playback; any pointerdown on the board, clicking **Plan**, Undo, or switching branches immediately cancels the animation and clears the preview board.
- **[Models without native `tool_calls` support]** → Invalid/missing tool calls degrade cleanly to deterministic `ui_actions` built from verified Stockfish facts (e.g. punishing-piece highlights + refutation `show_line` frames).
- **[Fork proliferation]** → Cap active forks per game at 20 and allow one-click deletion of sandbox forks.
