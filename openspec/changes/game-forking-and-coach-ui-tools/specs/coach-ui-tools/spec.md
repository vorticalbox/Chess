# Spec Delta: coach-ui-tools

## Purpose

Gives the coach LLM validated visual board-demonstration tools (auto-rendered square highlights and SVG arrows, auto-animated preview lines with replay controls, and click-to-open sandbox forks) across Ollama, OpenAI, and Anthropic without ever mutating the real mainline game or leaking hidden best moves.

## ADDED Requirements

### Requirement: Unified tool-calling transport across all three LLM providers
`CoachLLM` (powered by `go.laravel.com/ai`) MUST translate tool definitions and normalize returned `ToolCalls` (`[]ToolCall{Name, Arguments}`) consistently across `ollama`, `openai`, and `anthropic` (including reasoning and extended-thinking modes). Under Anthropic extended thinking, tools MUST use automatic/`auto` tool choice and MUST NEVER send forced `tool_choice`.

#### Scenario: Tool call normalized across providers
- **WHEN** `CoachLLM.Chat()` is called with `Tools` under `LLM_API=ollama`, `LLM_API=openai`, or `LLM_API=anthropic` and the model invokes `highlight_squares`
- **THEN** the adapter returns a normalized `ToolCalls` slice containing `{Name: "highlight_squares", Arguments: ...}` alongside any text `Content`

### Requirement: Visual board-demonstration toolset and activation behavior
The coach MUST have access to four visual UI actions delivered as structured `ui_actions`:
- `highlight_squares` and `draw_arrows`: MUST auto-render immediately on the SVG annotation overlay / board squares (clearing automatically on move, branch switch, new reply, or manual clear).
- `show_line`: MUST auto-animate once on the non-destructive preview board when the reply arrives (cancellable immediately by any user board interaction, returning cleanly to the active position) AND attach persistent step/replay controls to the message.
- `open_fork`: MUST render a one-click **"Try this fork: <label>"** button inside the message (never auto-switching the active board behind the user's back) wired to `POST /api/branch/fork`.

#### Scenario: Coach highlights a missed defender and draws a threat arrow immediately
- **WHEN** the coach explains why `Ng4+` fails in the `h3` pawn position and invokes `highlight_squares(["h3", "g4"])` and `draw_arrows([{"from": "h3", "to": "g4"}])`
- **THEN** the Play board immediately renders the highlighted squares and SVG arrow from `h3` to `g4` alongside the coach's text

#### Scenario: Coach auto-animates a preview line with user cancellation and replay
- **WHEN** the coach invokes `show_line` with `["Qxf1+", "Kh2", "Ng4+", "hxg4"]`
- **THEN** the UI immediately animates the sequence once on the preview layer (stopping cleanly if the user interacts with the board), returns to the active position, and keeps clickable step/replay controls in the message

#### Scenario: Coach offers a sandbox fork via click-to-open button
- **WHEN** the player says `"I'm torn between trying Na5 or Bd3"` and the coach invokes `open_fork`
- **THEN** the UI renders a one-click **"Try this fork"** button without forcibly switching the board until clicked, and clicking it creates and opens the sandbox fork without touching the mainline

### Requirement: Deterministic Go chess validation and mainline protection
Every coach UI tool call MUST be validated deterministically by `corentings/chess/v3` before reaching the UI: invalid square names and illegal moves MUST be rejected and logged, `show_line` sequences MUST be legal from their starting FEN, and no tool call MUST EVER commit moves on or mutate the real mainline game.

#### Scenario: Hallucinated illegal move in show_line rejected
- **WHEN** the LLM calls `show_line` containing an illegal move for the current board
- **THEN** the backend rejects that `ui_action`, logs the validation failure, and does not send broken move frames to the UI

#### Scenario: Tool call cannot mutate the mainline
- **WHEN** the coach invokes any combination of `highlight_squares`, `draw_arrows`, `show_line`, and `open_fork`
- **THEN** the mainline board FEN and move stack remain completely unchanged

### Requirement: Socratic non-leakage enforcement on visual tools
Whenever Socratic non-spoiling mode is active (`allow_answer=false` in chat, hints, or plan Nudge/Pointer), the backend MUST reject any tool call that reveals the hidden best move — including highlighting or drawing an arrow to/along a hidden best move, animating it in `show_line`, or seeding `open_fork` with an unmentioned best move. In Play **Hints**, visual highlights/arrows MUST additionally obey the strict ban on all top-3 MultiPV destination squares and candidate player piece squares.

#### Scenario: Coach tries to draw an arrow for the hidden best move
- **WHEN** `allow_answer` is `false` in the `c6` test position (hidden best move `Qxe5`) and the LLM invokes `draw_arrows([{"from": "e7", "to": "e5"}])` or `show_line(["Qxe5"])`
- **THEN** the backend strips that leaking tool action and logs the Socratic leak block while allowing non-spoiling threat marks

#### Scenario: Visual tools permitted once player asks for the answer
- **WHEN** the player explicitly asks for the best move (`allow_answer=true`) and the coach invokes `show_line(["Qxe5"])`
- **THEN** the backend validates legality and delivers the `show_line` preview frames to the UI

### Requirement: Graceful degradation without tool-capable LLM
When no LLM is running or a model returns no tool calls, the backend MUST still attach deterministic visual `ui_actions` where appropriate (such as highlighting a verified punishing piece or non-leaking threat square and providing `show_line` frames for a checked plan's refutation) and render cleanly in the UI.

#### Scenario: Deterministic board highlights when LLM is offline
- **WHEN** a plan breaks on `Ng4+` (punished by the pawn on `h3`) while no LLM server is running
- **THEN** the fallback response still includes validated square/arrow highlights and refutation preview frames for the Play board
