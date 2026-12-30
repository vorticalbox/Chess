# Spec Delta: playable-move-tree

## Purpose

Upgrades the Play tab move history into an interactive SQLite-persisted playable move tree so players and the coach can fork from any move, play out multiple competing ideas independently, switch freely between branches and the mainline across restarts, and export the full nested tree to PGN.

## ADDED Requirements

### Requirement: Forking the game from any ply in Move History with SQLite persistence
The backend and Play UI MUST allow the player to select any ply in the Move History (in the mainline or an existing fork) and create a new labeled playable branch rooted at that position via `POST /api/branch/fork` (`generation`, `ply_index`, `label`, optional `seed_moves`), persisted to SQLite (`game_branches`) while preserving the mainline and all other forks untouched. A game MUST keep at most 20 forks.

#### Scenario: Forking from an earlier move to try a second idea
- **WHEN** the player is at move 12 on the mainline, clicks move 6 in the Move History, and clicks **Fork from here**
- **THEN** a new playable branch is created and persisted in SQLite starting from the move-6 position, becomes the active board, and the mainline through move 12 remains intact

#### Scenario: Creating two competing forks from the same position survives restart
- **WHEN** the player creates fork A (`"Try Na5"`) and fork B (`"Try Bd3"`) from move 6, plays moves in fork A, and restarts the server
- **THEN** auto-resume restores the mainline and both independent forks from SQLite without cross-branch contamination

### Requirement: Playing and planning inside a forked branch
While a forked branch is active, the player MUST be able to play real interactive moves against `OpponentEngine`, undo within that branch (stopping cleanly at `fork_ply` without rewinding the mainline), use Plan mode (anchoring saved plans to `(game_id, active_branch_id, ply_index)`), request Hints, and chat with the coach scoped to that branch's position.

#### Scenario: Playing out a fork against Stockfish
- **WHEN** the player switches into fork A and plays a legal move on the board
- **THEN** `OpponentEngine` replies inside fork A, fork A's branch history persists to SQLite, and the mainline move history remains unchanged

#### Scenario: Undo stops cleanly at the fork boundary
- **WHEN** the player clicks **Undo** inside a fork
- **THEN** only moves within the active fork are undone without erasing moves on the mainline or sibling forks

#### Scenario: Completing a sandbox fork does not change Elo
- **WHEN** the player checkmates, resigns, or draws inside a sandbox fork
- **THEN** the fork is marked finished for that branch view, the mainline game result stays unchanged, and `learner_profile.estimated_elo` is not updated

### Requirement: Switching and deleting branches in the Top Move Strip UI
Per `openspec/ui-design.md`, clicking any move in the horizontal Top Move Strip MUST preview that ply and open the anchored **Move & Fork Popover** offering **Fork from here** (with optional label) plus clickable pills for existing forks at that ply. While inside a fork, the Top Move Strip MUST render the single-row **Forked Breadcrumb** (muted mainline prefix → active fork chip/switcher + **Return to Mainline** → post-fork moves) alongside an unmistakable indigo `"SANDBOX FORK — NOT MAIN GAME"` banner, incrementing `generation`, resetting active LLM chat context, and persisting a branch-switch divider in `chat_messages` on every branch switch. Deleting a sandbox fork MUST remove it (and cascade-delete any plans anchored inside that fork) without affecting the mainline or other forks.

#### Scenario: Switching from a fork back to the mainline
- **WHEN** the player clicks **Return to Mainline** while viewing fork A
- **THEN** the board restores the mainline position, `generation` increments, and the chat panel inserts and persists a branch-switch divider

#### Scenario: Deleting a sandbox fork with saved plans
- **WHEN** the player deletes a sandbox fork that had saved plans anchored inside it
- **THEN** the fork and its fork-anchored plans are deleted from SQLite cleanly without affecting the mainline or sibling forks, returning to the mainline if the deleted fork was active

### Requirement: Exporting the full playable move tree to PGN
The session's PGN export MUST serialize the mainline together with all playable forks and saved plan branches (anchored on either mainline or forks) as valid nested PGN variations (`( ... )`) with branch labels and notes in `{ ... }` comments (using leaf comments where no move follows on a branch), parseable by `corentings/chess/v3` PGN parser.

#### Scenario: Round-trip PGN export with multiple forks and plans
- **WHEN** a game has a mainline, two playable forks rooted at move 6, and a saved plan inside fork A, and the player exports PGN
- **THEN** `corentings/chess/v3` PGN parser parses the entire nested tree cleanly with accurate labels and comments
