# Spec Delta: coach-ui-tools

## Purpose

Gives the coach LLM validated visual board-demonstration tools (highlighting squares, drawing arrows, animating lines on the preview board, and opening sandbox forks to try ideas) across Ollama, OpenAI, and Anthropic without ever letting the LLM mutate the real mainline game or leak hidden best moves.

## ADDED Requirements

### Requirement: Unified tool-calling transport across all three LLM providers
The shared LLM transport (`src/preflight.py`) MUST translate tool definitions and normalize returned `tool_calls` (`[{name, arguments}]`) consistently across `ollama`, `openai`, and `anthropic` without adding third-party SDK dependencies.

#### Scenario: Tool call normalized across providers
- **WHEN** `chat` is called with `tools` under `LLM_API=ollama`, `LLM_API=openai`, or `LLM_API=anthropic` and the model invokes `highlight_squares`
- **THEN** the adapter returns a normalized `tool_calls` list containing `{"name": "highlight_squares", "arguments": {...}}` alongside any text `message.content`

### Requirement: Visual board-demonstration toolset
The coach MUST have access to four visual UI actions delivered to the Play frontend as structured `ui_actions`: `highlight_squares` (square list + optional emphasis role/color), `draw_arrows` (`from`/`to` square pairs + optional role/color), `show_line` (preview-board move sequence animation with step/replay controls), and `open_fork` (creating or offering a labeled playable sandbox fork from a position so the user can try out an idea).

#### Scenario: Coach highlights a missed defender and draws a threat arrow
- **WHEN** the coach explains why `Ng4+` fails in the `h3` pawn position and invokes `highlight_squares(["h3", "g4"])` and `draw_arrows([{"from": "h3", "to": "g4"}])`
- **THEN** the Play board renders the highlighted squares and an SVG arrow from `h3` to `g4` alongside the coach's text

#### Scenario: Coach demonstrates a line on the preview board
- **WHEN** the coach invokes `show_line` with a validated move sequence such as `["Qxf1+", "Kh2", "Ng4+", "hxg4"]`
- **THEN** the UI displays a clickable/animated preview sequence on the board (with step controls and return to active position) without modifying the real game

#### Scenario: Coach opens a sandbox fork to try two competing ideas
- **WHEN** the player says `"I'm torn between trying Na5 or Bd3"` and the coach responds *"Let's try them!"* invoking `open_fork`
- **THEN** the UI offers/opens a labeled sandbox fork from the current position so the player can play out each idea without touching the mainline

### Requirement: Deterministic python-chess validation and mainline protection
Every coach UI tool call MUST be validated deterministically by `python-chess` before reaching the UI: invalid square names and illegal moves MUST be rejected and logged, `show_line` sequences MUST be legal from their starting FEN, and no tool call MUST EVER commit moves on or mutate the real mainline game.

#### Scenario: Hallucinated illegal move in show_line rejected
- **WHEN** the LLM calls `show_line` containing an illegal move for the current board
- **THEN** the backend rejects that `ui_action`, logs the validation failure, and does not send broken move frames to the UI

#### Scenario: Tool call cannot mutate the mainline
- **WHEN** the coach invokes any combination of `highlight_squares`, `draw_arrows`, `show_line`, and `open_fork`
- **THEN** the mainline board FEN and move stack remain completely unchanged

### Requirement: Socratic non-leakage enforcement on visual tools
Whenever Socratic non-spoiling mode is active (`allow_answer=False` in chat, hints, or plan Nudge/Pointer), the backend MUST reject any tool call that reveals the hidden best move — including highlighting its destination square as a suggested move, drawing an arrow along the best move, animating the best move in `show_line`, or seeding `open_fork` with an unmentioned best move.

#### Scenario: Coach tries to draw an arrow for the hidden best move
- **WHEN** `allow_answer` is `false` in the `c6` test position (hidden best move `Qxe5`) and the LLM invokes `draw_arrows([{"from": "e7", "to": "e5"}])` or `show_line(["Qxe5"])`
- **THEN** the backend strips that leaking tool action and logs the Socratic leak block while allowing non-spoiling threat highlights

#### Scenario: Visual tools permitted once player asks for the answer
- **WHEN** the player explicitly asks for the best move (`allow_answer=true`) and the coach invokes `show_line(["Qxe5"])`
- **THEN** the backend validates legality and delivers the `show_line` preview frames to the UI

### Requirement: Graceful degradation without tool-capable LLM
When no LLM is running or a model returns no tool calls, the backend MUST still attach deterministic visual `ui_actions` where appropriate (such as highlighting a verified punishing piece or threat square and providing `show_line` frames for a checked plan's refutation) and render cleanly in the UI.

#### Scenario: Deterministic board highlights when LLM is offline
- **WHEN** a plan breaks on `Ng4+` (punished by the pawn on `h3`) while no LLM server is running
- **THEN** the fallback response still includes validated square/arrow highlights and refutation preview frames for the Play board
