# Spec Delta: playable-move-tree

## Purpose

Upgrades the Play tab move history into an interactive playable move tree so players and the coach can fork from any move, play out multiple competing ideas independently, switch freely between branches and the mainline, and export the full tree to PGN.

## ADDED Requirements

### Requirement: Forking the game from any ply in Move History
The backend and Play UI MUST allow the player to select any ply in the Move History (including the starting position or any move in the mainline or an existing fork) and create a new playable branch rooted at that position, preserving the mainline and all other forks untouched.

#### Scenario: Forking from an earlier move to try a second idea
- **WHEN** the player is at move 12 on the mainline, clicks move 6 in the Move History, and clicks **Fork from here**
- **THEN** a new playable branch is created starting from the move-6 FEN, becomes the active board, and the mainline through move 12 remains preserved and intact

#### Scenario: Creating two competing forks from the same position
- **WHEN** the player is deciding between two plans at move 6 and creates fork A (`"Try Na5"`) and fork B (`"Try Bd3"`) from that same ply
- **THEN** both forks coexist independently in the move tree and moves played inside fork A never modify fork B or the mainline

### Requirement: Playing and planning inside a forked branch
While a forked branch is active, the player MUST be able to play real interactive moves against Stockfish, undo within that branch (without crossing above the fork's root into another branch's moves), use Plan mode, request Hints, and chat with the coach scoped to that branch's position.

#### Scenario: Playing out a fork against Stockfish
- **WHEN** the player switches into fork A and plays a legal move on the board
- **THEN** Stockfish replies inside fork A, fork A's branch history advances, and the mainline move history remains unchanged

#### Scenario: Undo stops cleanly at the fork boundary or restores cleanly
- **WHEN** the player clicks **Undo** inside a fork
- **THEN** only moves within the active fork are undone without erasing moves on the mainline or sibling forks

### Requirement: Switching between mainline and forks in the Move History UI
The Play tab Move History MUST display the mainline and all forked branches clearly (with branch labels, fork point indicators, and active-branch highlighting) and allow one-click switching between any branch and the mainline, invalidating stale in-flight coaching requests via `generation` and resetting active LLM chat context while preserving visible chat history.

#### Scenario: Switching from a fork back to the mainline
- **WHEN** the player clicks **Return to Mainline** (or a mainline move) while viewing fork A
- **THEN** the board restores the mainline position, `generation` increments so stale fork requests are ignored, and the chat panel inserts a branch/position-change divider

#### Scenario: Deleting a sandbox fork
- **WHEN** the player deletes a sandbox fork that is no longer needed
- **THEN** that fork is removed from the move tree without affecting the mainline or other forks, returning to the mainline if the deleted fork was active

### Requirement: Exporting the full playable move tree to PGN
The session's PGN export MUST serialize the mainline together with all playable forks (and saved plan branches) as standard nested PGN variations (`( ... )`) with branch labels and notes in PGN comments (`{ ... }`), producing valid PGN parseable by `python-chess`.

#### Scenario: Round-trip PGN export with multiple forks
- **WHEN** a game has a mainline plus two playable forks rooted at move 6 and the player copies/exports the PGN
- **THEN** the exported PGN contains the mainline and both forks as valid `( ... )` variations with label comments, and `chess.pgn.read_game()` parses the entire tree cleanly
