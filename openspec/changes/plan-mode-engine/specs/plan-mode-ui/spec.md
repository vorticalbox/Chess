# Spec Delta: plan-mode-ui

## Purpose

Adds an interactive, non-destructive Plan workflow to the Play tab so players can sketch legal moves for both sides (1–8 plies, including pawn promotions), attach an optional intention note, review move-by-move verdicts, and replay refutations on the board.

## ADDED Requirements

### Requirement: Entering and exiting Plan mode on the Play tab
The Play tab MUST provide a **Plan** button when it is the human player's turn in an active game, including when the human is Black. Entering Plan mode MUST display a clear `"Planning"` banner, an optional `"What are you trying to do?"` text input, and **Undo**, **Done**, and **Cancel** controls. `Escape` MUST cancel Plan Mode and restore the live position.

#### Scenario: Entering Plan mode
- **WHEN** the player clicks **Plan** during their turn on the Play tab
- **THEN** the board enters planning mode with a visible `"Planning"` banner, the `"What are you trying to do?"` note input, and **Undo**, **Done**, and **Cancel** buttons

#### Scenario: Cancelling a plan
- **WHEN** the player makes one or more moves in Plan mode and clicks **Cancel**
- **THEN** the tentative moves and note are discarded, planning mode exits, and the board returns to the real live position

### Requirement: Legal moves for both sides without touching the real game
While in Plan mode, the player MUST be able to move pieces for both sides (alternating turns) restricted strictly to legal moves (1 to 8 plies, stopping automatically if the planned board reaches checkmate or stalemate, and using the shared pawn promotion picker when promoting), with **Undo** stepping back one ply inside the plan. Moving pieces in Plan mode MUST NEVER call `/api/move`, mutate the live game state, or trigger Stockfish to play a move.

#### Scenario: Stepping forward and undoing inside a plan
- **WHEN** the player plays a move for their side and then a predicted reply for the opponent in Plan mode, then clicks **Undo**
- **THEN** the planning board steps back one ply to after the player's first move, while the live game history and turn remain untouched

#### Scenario: Eight-ply limit and game-over stop in UI
- **WHEN** the player reaches 8 plies or a checkmate/stalemate position inside Plan mode
- **THEN** the UI prevents adding further plies, indicates why stepping stopped, and allows **Undo**, **Done**, or **Cancel**

#### Scenario: Pawn promotion inside Plan mode
- **WHEN** the player moves a pawn to the 8th/1st rank inside Plan mode
- **THEN** the shared promotion picker lets the player pick Q/R/B/N and steps the planning board via `/api/plan/legal` without touching the live game

#### Scenario: Live game mutation blocked during planning
- **WHEN** the player enters Plan mode and moves pieces on the board
- **THEN** no `/api/move` request is sent and the opponent engine is never triggered

### Requirement: Submitting a plan and viewing move-by-move verdicts
Clicking **Done** (enabled once at least 1 ply has been entered) MUST submit the plan (`generation`, UCI `moves`, and optional `note`) to `POST /api/plan/check`, exit planning mode back to the real position, and render the move-by-move plain-English verdict list in the Play coaching panel.

#### Scenario: Submitting a valid plan
- **WHEN** the player clicks **Done** after entering 1–8 legal planning moves
- **THEN** the board returns to the real position, `/api/plan/check` is called with the current `generation`, UCI moves, and note, the response includes `plan_id`, and the resulting move-by-move verdict card is rendered

#### Scenario: Plan invalidated by live game change
- **WHEN** the player clicks **New Game**, **Undo**, **Resign**, or loads another game while a plan is open or in flight
- **THEN** any active planning state is cleared and stale plan-check responses are ignored

### Requirement: Show me refutation replay on the board
When a checked plan has a break point and refutation line, the verdict card MUST provide a **Show me** button that animates the player's planned moves up to the break point on the preview board, plays the refutation reply (and short follow-up), pauses briefly so the player can see it, and then returns automatically to the real position.

#### Scenario: Replaying a broken plan with Show me
- **WHEN** the player clicks **Show me** on a broken plan result
- **THEN** the board plays the user's moves through the break ply, plays the refuting move(s) using the preview layer, and returns to the real live position without changing live game state
