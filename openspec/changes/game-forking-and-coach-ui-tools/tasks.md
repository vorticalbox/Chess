# Tasks: Playable Move History Forking and Visual Coach UI Tools

## 1. SQLite-Backed Playable Move Tree and Nested PGN Export

- [ ] 1.1 Implement `MoveTree` with SQLite-persisted branch storage (`main` plus playable forks anchored at `(parent_id, fork_ply)` with labels and root move stacks via `CoachStore` `game_branches`), safe fork-scoped undo, branch switching, cascading branch deletion (cleaning up fork-anchored `plan_branches`), and nested PGN variation export with comments. Verify with `go test -race` unit tests.
- [ ] 1.2 Integrate `MoveTree` into `ChessCoachSession` in Laravel Go, adding `POST /api/branch/fork`, `POST /api/branch/switch`, and `POST /api/branch/delete`, persisting branches and branch-switch chat dividers to SQLite, incrementing `generation`, resetting `chatContext`, and exposing branch metadata in `session.State()` (restored cleanly on startup auto-resume and `POST /api/games/load`). Verify with `go test -race` feature tests.

## 2. Cross-Provider Tool Calling and Validated Coach UI Tools

- [ ] 2.1 Complete `Tools` / `ToolCalls` support in `CoachLLM.Chat()` via `go.laravel.com/ai` across `ollama`, `openai`, and `anthropic` (compatible with reasoning and extended-thinking modes). Verify with `httptest.Server` round-trip unit tests.
- [ ] 2.2 Implement coach UI tool schemas and deterministic `corentings/chess/v3` validators for `highlight_squares`, `draw_arrows`, `show_line` (returning `LineFrames`), and `open_fork`, plus Socratic non-leakage filtering (including strict top-3 destination-square filtering for Hints), mainline immutability checks, and deterministic offline fallback `ui_actions`. Verify with `go test -race` unit tests.
- [ ] 2.3 Wire validated `ui_actions` into `POST /api/plan/chat`, `POST /api/plan/coach`, and `POST /api/hint` (persisting chat `ui_actions` in `chat_messages`), with a single follow-up turn if a model returns tool calls with empty prose. Verify with `go test -race` chat and hint tests.

## 3. Play Tab Move Tree UI and Board Annotation Overlay

- [ ] 3.1 Update the React + TypeScript horizontal Top Move Strip per `openspec/ui-design.md`: mark plies with forks (`⑂`), open the anchored **Move & Fork Popover** when clicking any move (**Fork from here** with optional label, existing fork pills with delete `×`, saved plans at that ply, **Back to live**), and render the single-row **Forked Move Strip Breadcrumb** (muted mainline prefix → active fork chip/switcher + **Return to Mainline** → post-fork moves) with the indigo `"SANDBOX FORK — NOT MAIN GAME"` banner when inside a fork. Verify with frontend TypeScript tests.
- [ ] 3.2 Add the SVG annotation overlay and square-highlight styling on `<ChessBoard>` to auto-render `highlight_squares` and `draw_arrows` (respecting board flip, auto-clearing on move/branch change + manual clear), auto-animate `show_line` once on arrival (cancellable on any user interaction, with persistent step/replay controls in the message), and render click-to-open **"Try this fork"** buttons for `open_fork` wired to `POST /api/branch/fork`. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 8 Verification

- [ ] 4.1 Update project documentation to cover Playable Move Tree Forking and Coach Visual UI Tools.
- [ ] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm all Phase 0–8 checks pass cleanly before stopping for user review.
