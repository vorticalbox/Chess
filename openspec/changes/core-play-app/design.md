# Design: Core Play Web Application and Interactive SVG Board

## Context

This is Phase 4 of the greenfield chess teaching system. It integrates Phase 1's engine abstraction, Phase 2's multi-provider LLM client, and Phase 3's SQLite store into a clean, runnable local web application without adding heavy web frameworks or frontend bundlers.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess rules, legal-move maps, promotion validation, draw claims, move grading, and PGN generation in Python (`python-chess` + `AnalysisEngine` / `OpponentEngine`).
- Keep `ChessCoachSession` completely testable via dependency injection (`analysis_engine`, `opponent_engine`, `store`, optional `llm_chat` callable).
- Build the Play web UI with clean reusable primitives (preview-board state, board coordinate projection, piece-glide animation, promotion picker overlay) so Phases 5–9 plug in cleanly without rewrites.
- Ensure the entire Play experience works smoothly with no LLM running (deterministic coaching templates + plain fallback indicator).

**Non-Goals:**
- WebSockets or SSE streaming (simple JSON fetch + `generation` token keeps concurrency deterministic).

## Decisions

### 1. Session architecture & concurrency (`ChessCoachSession`)
- `ChessCoachSession.__init__(analysis_engine=None, opponent_engine=None, store=None, llm_chat=None)`:
  - Defaults to `StockfishAnalysisEngine`, `StockfishOpponentEngine`, `CoachStore.from_env()`, and the multi-provider LLM `chat` function.
  - Holds `self.lock = threading.RLock()`, `self.generation` (monotonically incremented on every board/game transition to invalidate stale UI responses), `self.game_id`, `self.board`, `self.history`, `self.human_color`, `self.level`, and `self.model` (defaulting to `default_model()`).
  - On startup, calls `store.latest_active_game()`; if found, loads that game's board, history, branches, plans, and chat log automatically; otherwise creates a fresh default White game.
- **Legal moves map**: Serialize legal moves as `{from_sq: [{"to": to_sq, "uci": uci, "promotion": promo_char | None}]}` so the frontend knows exact legal targets and detects pawn-promotion moves (multiple moves sharing `(from, to)` with different promotions) without reimplementing chess rules in JavaScript.

### 2. Grounded single-move coaching & fallback visibility
- On each human move in `POST /api/move`:
  - Grade with `analysis_engine.top_moves(before, k=1)` + `analysis_engine.evaluate_move(before, move)` + `classify_move()`.
  - Record a deterministic `move_grade` row in `CoachStore` (`coaching_metrics`).
- In `POST /api/move/coach` (keyed by `(generation, ply)` so slow reasoning models never block opponent replies):
  - Build a compact verified-facts dict (played SAN, grade, `loss_cp`, best SAN if blunder/mistake, capture/check facts) and call the LLM adapter for 1–2 sentences of plain-English commentary; verify mentioned squares/moves against verified facts, retry once, or fall back to a deterministic template with `fallback: True`, `fallback_reason`, and `log_fallback()`.

### 3. Resign & Offer/Claim Draw
- **`POST /api/resign`**: Requires matching `generation` and an `active` game. Marks `status = "completed"`, `termination = "resign"`, `result = "0-1"` (if human is White) or `"1-0"` (if human is Black), persists to SQLite, increments `generation`, and returns updated state.
- **`POST /api/draw`**: Requires matching `generation` and an `active` game.
  - First checks automatic `python-chess` draw conditions (`can_claim_threefold_repetition()`, `can_claim_fifty_moves()`, `is_insufficient_material()`): if true, accepts immediately with matching `termination`.
  - Otherwise, if at least 20 plies (10 full moves) have been played, evaluates the board via `analysis_engine.evaluate_board()`: if `|cp| <= 50` (and no forced mate), accepts as mutual agreement (`termination = "draw_agreement"`, `result = "1/2-1/2"`); otherwise declines politely (`accepted: false`, keeping the game active).

### 4. Interactive SVG Web UI
- Pure HTML/CSS/JS with inline SVG chess pieces (standard Staunton-style glyphs/paths), a layered board container holding the squares/pieces, glide animation layer, visual effects layer, and ready for the SVG annotation overlay in Phase 8.
- Preview-board state (`{ fen, lastMove, checkSquare, label }`) renders any non-live board cleanly with a subtle banner and return-to-live button without touching live game state.
- Promotion picker: compact inline overlay showing Queen / Rook / Bishop / Knight choices when a move matches promotion entries in `legal_moves`, sending the exact 5-character UCI move (e.g. `e7e8q`).
- Plain fallback badge/banner on any coaching card where `fallback === true`, displaying `fallback_reason` clearly.
- Keep pure UI state helpers cleanly testable from Node without requiring a headless browser.

## Risks / Trade-offs

- **[Synchronous LLM coaching delaying opponent reply]** → Separating `POST /api/move` (fast deterministic grading + Stockfish reply) from `POST /api/move/coach` (keyed by `(generation, ply)`) keeps board interaction snappy even with slow reasoning models while still guaranteeing plain fallback visibility.
- **[Empty games cluttering Saved Games]** → Starting **New Game** while a game has 0 moves reuses/replaces the empty game row rather than cluttering SQLite with empty games; started unfinished games remain cleanly `active` and resumable.
