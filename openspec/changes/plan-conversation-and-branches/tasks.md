# Tasks: Conversational Plan Chat and Saved Plan Branches

## 1. Deterministic Chat Move Parser and Grounded Chat Engine

- [x] 1.1 Implement `ExtractChatMoves(pos, text)` to classify user chat messages into conceptual follow-up (`none`), unambiguous legal move/line (`line`, 1–8 plies), illegal move (`illegal`), or ambiguous move proposal (`ambiguous`, including ambiguous SAN matches and vague piece/move references). Verify with `go test -race` unit tests.
- [x] 1.2 Implement `ChatAboutPlan()` that runs extracted legal moves/lines through `CheckPlan()` (`AnalysisEngine`) before calling `CoachLLM`, returns a direct `"play it on the board in Plan mode"` response for ambiguous suggestions without guessing, withholds the better/best move from the prompt and blocks leaks in verification by default unless the player explicitly asks for the answer, grounds conceptual replies in the real position + active checked plan + current-position chat turns, retries once + falls back with `fallback: true`, and works with no LLM running. Verify with `go test -race` unit tests.

## 2. SQLite-Backed Branches, Chat Persistence, Context Lifecycle, and PGN Export

- [x] 2.1 Wire `ChessCoachSession` in Laravel Go to persist checked plans into `CoachStore` (`plan_branches`, anchored to `(game_id, branch_id, ply_index)`) and persist chat turns + position-change dividers into `CoachStore` (`chat_messages`), expose `plan_branches` and `chat_messages` in `State()` (restored cleanly on startup auto-resume and `POST /api/games/load`), trim future plans cleanly on `Undo()`, reset active LLM `chatContext` on board changes, and expose `POST /api/plan/chat` (rejecting stale `generation` or mismatched `fen`). Verify with `go test -race` feature tests.
- [x] 2.2 Update `ChessCoachSession.ExportPGN()` to export saved plan branches as standard PGN variations (`( ... )`) with sanitized `{ ... }` comments (and cleanly record leaf-anchored plans as leaf PGN comments without corrupting mainline moves). Verify round-trip parsing with `corentings/chess/v3`'s PGN parser.

## 3. Play Tab Chat UI and Saved Branch Reopener

- [x] 3.1 Add the side-by-side React + TypeScript chat box (scrollable message log, text input, send control, and explicit reveal-answer helper) to the Play UI wired to `POST /api/plan/chat`, displaying plain fallback indicators on fallback replies, restoring persisted chat history + dividers on reload/load, and never allowing chat replies to mutate the live board. Verify with frontend TypeScript tests.
- [x] 3.2 Mark plies with saved plan branches on the horizontal Top Move Strip and list them inside the clicked move's popover per `openspec/ui-design.md` so clicking any saved plan reopens its note, move-by-move verdict, and preview/**Show me** replay starting from its anchored position without touching the live game. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 7 Verification

- [x] 4.1 Update project documentation to cover Plan chat, persisted chat history, Stockfish-checked move suggestions in chat, saved plan branches, and PGN export with variations and comments.
- [x] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, verifying all tests pass with and without an LLM running, before stopping for user review.
