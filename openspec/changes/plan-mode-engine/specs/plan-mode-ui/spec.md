# Spec Delta: plan-mode-ui

## Purpose

Adds an interactive, non-destructive Plan workflow to the Play tab so players can sketch legal moves for both sides, attach an optional intention note, review move-by-move verdicts, and replay refutations on the board.

## ADDED Requirements

### Requirement: Entering and exiting Plan mode on the Play tab
The Play tab MUST provide a **Plan** button when it is the player's turn in an active game. Entering Plan mode MUST display a clear `"Planning"` banner, an optional `"What are you trying to do?"` text input, and **Undo**, **Done**, and **Cancel** controls.

#### Scenario: Entering Plan mode
- **WHEN** the player clicks **Plan** during their turn on the Play tab
- **THEN** the board enters planning mode with a visible `"Planning"` banner, the `"What are you trying to do?"` note input, and **Undo**, **Done**, and **Cancel** buttons

#### Scenario: Cancelling a plan
- **WHEN** the player makes one or more moves in Plan mode and clicks **Cancel**
- **THEN** the tentative moves and note are discarded, planning mode exits, and the board returns to the real live position

### Requirement: Legal moves for both sides without touching the real game
While in Plan mode, the player MUST be able to move pieces for both sides (alternating turns) restricted strictly to legal moves up to 8 plies, with **Undo** stepping back one ply inside the plan. Moving pieces in Plan mode MUST NEVER call `/api/move`, mutate the live game state, or trigger Stockfish to play a move.

#### Scenario: Stepping forward and undoing inside a plan
- **WHEN** the player plays a move for their side and then a predicted reply for the opponent in Plan mode, then clicks **Undo**
- **THEN** the planning board steps back one ply to after the player's first move, while the live game history and turn remain untouched

#### Scenario: Eight-ply limit in UI
- **WHEN** the player has entered 8 plies in Plan mode
- **THEN** the UI prevents adding a 9th ply and indicates the 8-ply plan limit has been reached

#### Scenario: Live game mutation blocked during planning
- **WHEN** the player enters Plan mode and moves pieces on the board
- **THEN** no `/api/move` request is sent and the opponent engine is never triggered

### Requirement: Submitting a plan and viewing move-by-move verdicts
Clicking **Done** MUST submit the plan (`generation`, UCI `moves`, and optional `note`) to `POST /api/plan/check`, exit planning mode back to the real position, and render the move-by-move plain-English verdict list in the Play coaching panel.

#### Scenario: Submitting a valid plan
- **WHEN** the player clicks **Done** after entering legal planning moves
- **THEN** the board returns to the real position, `/api/plan/check` is called with the current `generation`, UCI moves, and note, and the resulting move-by-move verdict card is rendered

#### Scenario: Plan invalidated by live game change
- **WHEN** the player clicks **New Game** or **Undo** on the live game while a plan is open or in flight
- **THEN** any active planning state is cleared and stale plan-check responses are ignored

### Requirement: Show me refutation replay on the board
When a checked plan has a break point and refutation line, the verdict card MUST provide a **Show me** button that animates the player's planned moves up to the break point on the preview board, plays the refutation reply (and short follow-up), pauses briefly so the player can see it, and then returns automatically to the real position.

#### Scenario: Replaying a broken plan with Show me
- **WHEN** the player clicks **Show me** on a broken plan result
- **THEN** the board plays the user's moves through the break ply, plays the refuting move(s) using the preview layer, and returns to the real live position without changing live game state
