# Spec Delta: plan-branches

## Purpose

Persists each checked plan in SQLite (`plan_branches`) anchored to `(game_id, branch_id, ply_index)` with the player's note and verified verdict, enabling one-click reopening across restarts and standard PGN export with variations and comments.

## ADDED Requirements

### Requirement: Saving checked plans as position-anchored SQLite branches
Whenever a plan is checked via `POST /api/plan/check`, the session MUST persist it in SQLite (`CoachStore` `plan_branches`) anchored to its `(game_id, branch_id, ply_index)` and starting FEN, preserving the ordered UCI/SAN moves, optional player note, verified verdict summary, and break/refutation data across server restarts and past-game loads. A game MUST keep at most 50 saved plans; checking a 51st plan drops the oldest plan on that game.

#### Scenario: Multiple plans saved from the same position survive restart
- **WHEN** the player checks two different plans from move 19, restarts the server, and auto-resumes the game
- **THEN** both plans remain persisted and anchored at ply 19, each retaining its own moves, note, and verified result

#### Scenario: Undo trims invalidated future plans while New Game preserves earlier games
- **WHEN** the player undoes moves back past a ply where a later plan branch was anchored
- **THEN** plans anchored beyond the current branch ply are removed cleanly while plans at or before the current ply remain valid; starting a **New Game** starts a fresh game row with an empty plan list without deleting earlier games' saved plans in SQLite

### Requirement: Reopening a saved plan branch in the UI
The Play tab MUST mark plies with saved plan branches on the horizontal Top Move Strip (and list them inside the clicked move's popover per `openspec/ui-design.md`) so the player can click any saved plan to reopen its verdict, inspect its note, and replay its moves or **Show me** refutation on the preview board without mutating the live game.

#### Scenario: Reopening an earlier plan branch
- **WHEN** the player clicks a saved plan branch from move 11 later in the game
- **THEN** the UI opens that plan's note, move-by-move verdict, and clickable replay frames (starting from the move-11 FEN) on the preview board while leaving the live game position untouched

### Requirement: PGN export with plan variations and safe leaf comments
The session's PGN export MUST include saved plan branches anchored before played moves as standard PGN variations (`( ... )`) with sanitized `{ ... }` comments recording the player's note and verified verdict, and MUST record leaf-anchored plans (where no real move has been played yet) as PGN comments on the leaf node without turning a planned line into a mainline move, producing valid PGN parseable by `corentings/chess/v3` PGN parser.

#### Scenario: Exporting a game with a mid-game saved plan and note
- **WHEN** a game has a saved plan `Qxf1+ Kh2 Ng4+` anchored before a played move 19 with note `"keep checking"` and the player copies/exports the PGN
- **THEN** the exported PGN contains `( 19... Qxf1+ 20. Kh2 Ng4+ )` as a variation off the mainline node with a comment containing the player's note and verdict, and `corentings/chess/v3` PGN parser parses it cleanly

#### Scenario: Exporting a game with a leaf-anchored saved plan
- **WHEN** the player checks a plan at the current end of the game before committing a real move and exports PGN
- **THEN** the mainline move sequence remains uncorrupted, the leaf node carries a sanitized PGN comment recording the planned line and verdict, and `corentings/chess/v3` PGN parser parses it cleanly
