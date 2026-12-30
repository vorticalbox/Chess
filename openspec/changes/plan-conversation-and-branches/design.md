# Design: Conversational Plan Chat and Saved Plan Branches

## Context

This is Phase 7 of the greenfield Go + Laravel Go chess teaching system. By Phase 7 we have:
- `AnalysisEngine`, `OpponentEngine`, `ClassifyMove`, `LineFrames` (Phase 1)
- Multi-provider `CoachLLM` adapter over `go.laravel.com/ai` with fallback logging (Phase 2)
- `CoachStore` with `plan_branches` and `chat_messages` tables (Phase 3)
- Runnable Laravel Go + Inertia/React/TypeScript Play app and SVG board UI (Phase 4)
- Deterministic `CheckPlan()` and Plan mode UI (Phase 5)
- Progressive `CoachPlan()`, Socratic hints, and `VerifyPlanOutput()` (Phase 6)

## Goals / Non-Goals

**Goals:**
- Route every chat move/line suggestion deterministically through Go (`corentings/chess/v3` + `AnalysisEngine` `CheckPlan`) BEFORE the LLM sees it.
- Fail closed on ambiguous move references by asking the player to play the line on the board in Plan mode.
- Persist both `plan_branches` and `chat_messages` to SQLite via `CoachStore` so restarting or reopening a past game restores all saved plans and visible chat history.
- Export clean, `corentings/chess/v3`-valid PGN variations with comments without corrupting mainline moves on leaf-anchored plans.

**Non-Goals:**
- Playable move-tree forks or SVG coach tool calls (Phase 8).
- Letting the LLM execute moves on the live board or alter game state.
- Free-form natural-language move guessing.

## Decisions

### 1. Deterministic move/line extraction and ambiguity detection
- Before calling `CoachLLM` on a user chat message, run `ExtractChatMoves(pos, text)` with four explicit outcomes:
  1. `kind == "none"`: pure conceptual/follow-up question about the current position or active checked plan. Proceed directly to grounded LLM reply.
  2. `kind == "line"` (`uciMoves []string`, 1–8 plies): unambiguous legal move(s) parsed via strict SAN/UCI matching on a cloned board copy. Run `CheckPlan(ctx, analysisEngine, boardCopy, uciMoves, ...)` first, attach the verified `chatPlanResult` to the prompt, and verify the LLM response against it.
  3. `kind == "illegal"` (`token string`): a clear move token (e.g. `Qh5` or `e2e5`) that is illegal on the board copy -> return a deterministic reply stating it is illegal in this position.
  4. `kind == "ambiguous"`: move-intent phrasing (`"what if"`, `"what about"`, `"could I"`, `"instead"`, `"move my"`, `"push"`, `"take with"`, `"play"`, `"capture"`) or an ambiguous SAN match (e.g. `Rd1` when two rooks can reach `d1`) without resolving to an unambiguous legal sequence -> return an immediate deterministic response asking the user to play the idea on the board in **Plan** mode (zero guessing, zero LLM call).

### 2. SQLite-persisted chat history vs active LLM context
- Maintain `chatContext` (`{ generation int64, fen string, turns []ChatTurn }`) on `ChessCoachSession` for the active LLM prompt window (capped at last 6–8 turns for the current position).
- Persist every user message, coach reply (`fallback`, `fallback_reason`, `ui_actions_json`), and position-change divider to `CoachStore` (`chat_messages` table, scoped to `game_id`).
- Whenever the active board FEN, `activeBranchID`, or `generation` changes (`PlayHumanMove`, `Undo`, branch switch), clear `chatContext` and append a persisted `role="divider"` entry (`"Position changed — new chat context"`) so visible history stays readable across reloads and past-game loads.
- Starting a **New Game** creates a fresh `game_id` row with an empty chat log while preserving the previous game's `chat_messages` and `plan_branches` intact in SQLite.

### 3. SQLite-persisted saved plan branches and PGN export
- Whenever `POST /api/plan/check` succeeds, persist a `plan_branches` row in `CoachStore` anchored to `(game_id, branch_id, ply_index)` containing `id`, `start_fen`, `moves_uci`, `moves_san`, `note`, `holds`, `break_ply`, and `result_json` (capped at 50 plans per game).
- **Undo & New Game semantics**:
  - `NewGame()` starts a new `game_id` without deleting earlier games' saved plans in SQLite.
  - `Undo()` removes/trims `plan_branches` in SQLite for the active `(game_id, branch_id)` whose `ply_index > len(history)` while keeping all plans at or before the current ply.
- **PGN Variation Export (`ExportPGN`)**:
  - Serialize the mainline moves recording each ply position.
  - For each saved plan anchored at `ply_index`:
    - **Before a played mainline move (`ply_index < len(history)`)**: attach as a secondary `( ... )` PGN variation off the mainline node with a sanitized `{ ... }` comment (stripping `{`/`}`) combining the note and verified verdict summary.
    - **At the current leaf (`ply_index == len(history)`, no real move played yet)**: append a sanitized PGN comment directly on the leaf node (`{ Planned line: 19... Qxf1+ 20. Kh2 Ng4+ | Note: keep checking | Verdict: ... }`) rather than emitting a root-trailing variation that corrupts the mainline. Once a real move is played from that ply, subsequent exports emit it as a standard `( ... )` variation automatically.
  - Verify round-trip parseability with `corentings/chess/v3`'s PGN parser.

### 4. Socratic non-spoiling gating, verification, and fallback
- **Prompt-level withholding**: `ChatAboutPlan()` strips `best_move` (`best_san`, `best_uci`, `best_pv`) from the active plan and any newly checked chat-line payload by default (`allowAnswer=false`).
- **Explicit answer unlock**: session `allowAnswer` becomes `true` only when the player explicitly asks for the answer/best move (explicit UI `reveal_answer: true` flag or unambiguous opt-in phrases like `"what's the best move"`, `"tell me the answer"`, `"what should I play instead"`) or has already unlocked plan **Answer** or hint **Show me the answer** for that live position. The flag resets on every position or branch change.
- `POST /api/plan/chat` accepts `{ generation, fen, message, model, reveal_answer }`.
- **Verification & fallback**: Reuse `VerifyPlanOutput` (extended for chat turns) so every mentioned move, square, and capture is checked against the real board, active plan facts, and any newly checked chat line — rejecting hidden best-move leaks when `allowAnswer=false` — retrying once and falling back to a deterministic non-spoiling template with `fallback: true`, `fallback_reason`, and `LogFallback()`.

## Risks / Trade-offs

- **[False positives in ambiguity detection on general conceptual questions]** → Distinguish move-suggestion phrasing (`"what if I play..."`, `"could I move my knight..."`) from non-move questions (`"why did that break?"`, `"what does their pawn guard?"`) and unit-test both categories explicitly.
- **[Restored chat log vs active LLM context after restart]** → On startup auto-resume or `POST /api/games/load`, restore the full visible `chat_messages` log for display while seeding `chatContext` ONLY from messages matching the resumed `(activeBranchID, currentFEN)` after the last divider, keeping LLM context clean and bounded.
