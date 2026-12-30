# Design: Core Play Web Application and Interactive SVG Board

## Context

This is Phase 4 of the greenfield Go + Laravel Go chess teaching system. It integrates Phase 1's engine abstraction, Phase 2's `CoachLLM` adapter, and Phase 3's SQLite `CoachStore` into a runnable Laravel Go web application with an **Inertia + React + TypeScript + Tailwind** frontend.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess rules, legal-move maps, promotion validation, draw claims, move grading, and PGN generation in Go (`corentings/chess/v3` + `AnalysisEngine` / `OpponentEngine`) with zero chess rule duplication in TypeScript.
- Keep `ChessCoachSession` completely testable via explicit dependency injection (`AnalysisEngine`, `OpponentEngine`, `CoachStore`, `CoachLLM`) wired at startup in Laravel Go's services setup.
- Build modular React + TypeScript board primitives (reusable SVG board, coordinate projection, piece-glide animation, preview-board overlay state, pawn promotion picker) so Phases 5–9 plug in cleanly without rewrites.
- Ensure the entire Play experience works smoothly with no LLM running (deterministic coaching templates + plain fallback indicator).

**Non-Goals:**
- WebSocket broadcasting for basic turn-by-turn moves in Phase 4 (clean JSON/Inertia requests + `generation` token keep board concurrency deterministic and simple).

## Decisions

### 1. Session architecture & concurrency (`ChessCoachSession`)
- `NewChessCoachSession(analysis AnalysisEngine, opponent OpponentEngine, store CoachStore, llm CoachLLM)`:
  - Guarded by `sync.Mutex`, holding `generation int64` (monotonically incremented on every board/game transition to invalidate stale UI responses), `gameID`, active `chess.Position` + move stack, `history`, `humanColor`, `level`, and `model` (defaulting to `llm.DefaultModel()`).
  - On startup, calls `store.LatestActiveGame(ctx)`; if found, loads that game's position, history, branches, plans, and chat log automatically; otherwise creates a fresh default White `beginner` game.
  - Bind the HTTP server to `127.0.0.1` using `PORT`. Mutating JSON routes honor Laravel/Inertia CSRF. Concurrent browser tabs share one session; stale `generation` is rejected with HTTP 400.
- **Legal moves map**: Serialize legal moves as `map[string][]LegalMoveOption` (`fromSq -> [{to, uci, promotion}]`) so the React board knows exact legal targets and detects pawn-promotion moves (multiple moves sharing `(from, to)` with different promotions) without implementing chess rules in TypeScript.
- **Human color**: `POST /api/new_game` accepts `color` `white` or `black` (default `white`). The board orients to the human. If the human is Black, `OpponentEngine` immediately plays White's first move before accepting human input. **Undo** is disabled until the human has made at least one move; thereafter Undo rewinds the last human+opponent pair, or a single human ply if the opponent has not replied.
- **Game over**: After every human or engine move, detect checkmate, stalemate, insufficient material, threefold repetition, and the fifty-move rule via `corentings/chess/v3`. Mark the game `completed`, set `result`/`termination`, persist, block further moves, and export the matching PGN result.
- **Session payloads**: `GET /api/status` and move responses include White-POV `board_eval` from `EvaluateBoard` at 35000 nodes, `MaterialSnapshot` captured lists + `material_delta`, `human_color`, and game completion fields. The eval bar reads `board_eval` and stays hidden until toggled.
- **Model switching**: `POST /api/model` takes `{ generation, model }`, stores the session model, and returns updated status.

### 2. Grounded single-move coaching & fallback visibility
- On each human move in `POST /api/move`:
  - Grade with `analysis.TopMoves(ctx, before, 1, ...)` + `analysis.EvaluateMove(ctx, before, move, ...)` + `ClassifyMove(...)`.
  - Record a deterministic `move_grade` row in `CoachStore` (`coaching_metrics`) whose `detail_json` includes `fen_before`, `eval_before_cp`, `played_san`, and `played_uci`.
- In `POST /api/move/coach` (keyed by `(generation, ply)` so slow reasoning models never block opponent replies):
  - Build a compact verified-facts struct (played SAN, grade, `loss_cp`, best SAN if blunder/mistake, capture/check facts) and call `CoachLLM.Chat()` for 1–2 sentences of plain-English commentary.
  - `VerifyMoveCoach(facts, text)` rejects any SAN/UCI/square that is not in the verified facts or true on the before/after boards. After the move is already played, naming the best move on a mistake/blunder is allowed.
  - Retry once, or fall back to a deterministic template with `fallback: true`, `fallback_reason`, and structured `LogFallback()`.
  - Persist the coaching card to `chat_messages` (`role="coach"`) so auto-resume restores commentary after restart.

### 3. Resign & Offer/Claim Draw
- **`POST /api/resign`**: Requires matching `generation` and an `active` game. Marks `status = "completed"`, `termination = "resign"`, `result = "0-1"` (if human is White) or `"1-0"` (if human is Black), persists to SQLite, increments `generation`, and returns updated state.
- **`POST /api/draw`**: Requires matching `generation` and an `active` game.
  - First checks automatic draw conditions via `corentings/chess/v3` (threefold repetition, 50-move rule, insufficient material): if true, accepts immediately with matching `termination`.
  - Otherwise, if at least 20 plies (10 full moves) have been played, evaluates the board via `analysis.EvaluateBoard(ctx, pos, ...)`: if `|cp| <= 50` (and no forced mate), accepts as mutual agreement (`termination = "draw_agreement"`, `result = "1/2-1/2"`); otherwise declines politely (`accepted: false`, keeping the game active).

### 4. Inertia + React + TypeScript + Tailwind Play UI
- Follow `openspec/ui-design.md` for layout, visual aesthetic, and ergonomics:
  - **Layout**: Compact header bar, **horizontal Past Moves strip across the top** (click any move to preview that ply non-destructively via `previewState`), and a **2-column workspace** below with the large SVG Board Zone on the left and the Coach & Chat Rail on the right.
  - **Theme**: Dark Slate Studio (`slate-950` / `slate-900`) + Warm Walnut/Cream SVG board (`#8b6344` / `#eddcc4`).
  - **Ergonomics**: Eval bar OFF by default (toggleable in header), captured pieces & material delta strips above/below the board, keyboard shortcuts (`ArrowLeft`/`ArrowRight`/`Home`/`End`/`Esc`, disabled inside text inputs), and muteable synthesized Web Audio move/capture/check cues.
- Initial page render uses `inertia.Render` to pass typed session props directly to the React Play page, while high-frequency board moves, planning steps, and async coaching requests call typed JSON endpoints validated with `generation`.
- Reusable `<ChessBoard>` React component renders crisp inline SVG Staunton-style pieces, supports click-to-move, drag-and-drop, orientation flip, piece-glide transitions, check highlights, a non-destructive `previewState` (`{ fen, lastMove, checkSquare, label }`), and an overlay slot ready for Phase 8's SVG annotation arrows/highlights.
- Promotion picker modal displays Queen / Rook / Bishop / Knight choices when a move matches promotion entries in `legal_moves`, submitting the 5-character UCI string (e.g. `e7e8q`).
- Plain fallback badge/banner on every coaching card where `fallback === true`, showing `fallback_reason` clearly.
- PGN headers: `Event "Chess Coach"`, `Site "Local"`, `White`/`Black` = `"Player"` or `"Stockfish"` according to `human_color`, `Result` matching the completed game or `*`.
- Phase 4 UI follows the Phase 4 chrome subset in `openspec/ui-design.md`.

## Risks / Trade-offs

- **[Synchronous LLM coaching delaying opponent reply]** → Separating `POST /api/move` (fast deterministic grading + Stockfish reply) from `POST /api/move/coach` (keyed by `(generation, ply)`) keeps board interaction snappy even with slow reasoning models while guaranteeing plain fallback visibility.
- **[Empty games cluttering Saved Games]** → Starting **New Game** while a game has 0 moves reuses/replaces the empty game row rather than cluttering SQLite with empty games; started unfinished games remain cleanly `active` and resumable.
