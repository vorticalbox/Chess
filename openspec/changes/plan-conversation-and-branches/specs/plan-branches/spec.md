# Spec Delta: plan-branches

## Purpose

Saves each checked plan in the active game session as a branch anchored to the position where it began (with the player's note and verified verdict), enabling one-click reopening on the board and standard PGN export with variations and comments.

## ADDED Requirements

### Requirement: Saving checked plans as position-anchored branches
Whenever a plan is checked via `POST /api/plan/check`, the session MUST save it in memory as a branch anchored to its starting ply index and starting FEN, preserving the ordered UCI/SAN moves, the player's optional note, the verified verdict summary, and the break/refutation data.

#### Scenario: Multiple plans saved from the same position
- **WHEN** the player checks two different plans from move 19 before playing a real move
- **THEN** both plans are saved as distinct branches anchored at ply 19, each retaining its own moves, note, and verified result

#### Scenario: Undo trims or preserves branches consistently with live history
- **WHEN** the player undoes moves back past a ply where a later plan branch was anchored
- **THEN** branches anchored beyond the current live history ply are removed (or cleanly detached) while branches anchored at or before the current ply remain valid, and starting a New Game clears all saved branches

### Requirement: Reopening a saved plan branch in the UI
The Play tab MUST list saved plan branches alongside the move history (anchored to their starting position) so the player can click any saved plan to reopen its verdict, inspect its note, and replay its moves or **Show me** refutation on the preview board without mutating the live game.

#### Scenario: Reopening an earlier plan branch
- **WHEN** the player clicks a saved plan branch from move 11 later in the game
- **THEN** the UI opens that plan's note, move-by-move verdict, and clickable replay frames (starting from the move-11 FEN) on the preview board while leaving the live game position untouched

### Requirement: PGN export with plan variations and comments
The session's PGN export MUST include every saved plan branch as a standard PGN variation (`( ... )`) attached to the mainline node where the plan started, with PGN comments (`{ ... }`) recording the player's note (when present) and the verified plan verdict, producing valid PGN parseable by `python-chess`.

#### Scenario: Exporting a game with a saved plan and note
- **WHEN** a game has a saved plan `Qxf1+ Kh2 Ng4+` anchored before move 19 with note `"keep checking"` and the player copies/exports the PGN
- **THEN** the exported PGN contains `( 19... Qxf1+ 20. Kh2 Ng4+ )` as a variation off the mainline node with a comment containing the player's note and verdict, and `chess.pgn.read_game()` parses the exported PGN cleanly without errors

#### Scenario: Exporting a game with no saved plans
- **WHEN** a game has no saved plans and the player copies/exports the PGN
- **THEN** the exported PGN matches the existing clean mainline format
