# Design: Core Play Web Application and Interactive SVG Board

## Context

See `proposal.md` for motivation. This is Phase 4 of the greenfield chess teaching system. It integrates Phase 1 (`src/engine.py`), Phase 2 (`src/llm.py`), and Phase 3 (`src/storage.py`) into a clean, runnable local web app without adding Flask/FastAPI/React or any bundler.

## Goals / Non-Goals

**Goals:**
- Keep 100% of chess rules, legal-move maps, promotion validation, draw claims, move grading, and PGN generation in Python (`python-chess` + `AnalysisEngine` / `OpponentEngine`).
- Keep `ChessCoachSession` completely testable via dependency injection (`analysis_engine`, `opponent_engine`, `store`, optional `llm_chat` callable).
- Build `src/web_ui.html` with clean reusable primitives (`previewState`, `sqToGridPos()`, `animatePieceGlide()`, `renderBoard()`, promotion picker modal) so Phases 5–9 plug in cleanly without rewrites.
- Ensure the entire Play experience works smoothly with no LLM running (deterministic coaching templates + plain fallback indicator).

**Non-Goals:**
- Legacy PGN Review or FEN Analyzer tabs (kept out of greenfield scope to stay focused on interactive teaching).
- WebSockets or SSE streaming (simple JSON fetch + `generation` token keeps concurrency deterministic).

## Decisions

### 1. Session architecture & concurrency (`src/web_app.py::ChessCoachSession`)
- `ChessCoachSession.__init__(analysis_engine=None, opponent_engine=None, store=None, llm_chat=None)`:
  - Defaults to `StockfishAnalysisEngine`, `StockfishOpponentEngine`, `CoachStore.from_env()`, and `src.llm.chat`.
  - Holds `self.lock = threading.RLock()`, `self.generation` (monotonically incremented on every board/game transition to invalidate stale UI responses), `self.game_id`, `self.board`, `self.history`, `self.human_color`, `self.level`, and `self.model` (defaulting to `src.llm.default_model()`).
  - On startup, calls `store.latest_active_game()`; if found, loads that game's board, history, branches, plans, and chat log automatically; otherwise creates a fresh default White game.
- **Legal moves map**: Serialize legal moves as `{from_sq: [{"to": to_sq, "uci": uci, "promotion": promo_char | None}]}` so `src/web_ui.html` knows exact legal targets and detects pawn-promotion moves (multiple moves sharing `(from, to)` with different promotions) without reimplementing chess rules in JS.

### 2. Grounded single-move coaching & fallback visibility
- On each human move in `POST /api/move`:
  - Grade with `analysis_engine.top_moves(before, k=1)` + `analysis_engine.evaluate_move(before, move)` + `classify_move()`.
  - Record a deterministic `move_grade` row in `CoachStore` (`coaching_metrics`).
  - Build a compact verified-facts dict (played SAN, grade, `loss_cp`, best SAN if blunder/mistake, capture/check facts) and optionally call `src/llm.chat()` for 1–2 sentences of plain-English commentary; verify mentioned squares/moves against verified facts, retry once, or fall back to a deterministic template with `fallback: True`, `fallback_reason`, and `src.llm.log_fallback()`.

### 3. Resign & Offer/Claim Draw
- **`POST /api/resign`**: Requires matching `generation` and an `active` game. Marks `status = "completed"`, `termination = "resign"`, `result = "0-1"` (if human is White) or `"1-0"` (if human is Black), persists to SQLite, increments `generation`, and returns updated state.
- **`POST /api/draw`**: Requires matching `generation` and an `active` game.
  - First checks automatic `python-chess` draw conditions (`can_claim_threefold_repetition()`, `can_claim_fifty_moves()`, `is_insufficient_material()`): if true, accepts immediately with matching `termination`.
  - Otherwise, if at least 20 plies (10 full moves) have been played, evaluates the board via `analysis_engine.evaluate_board()`: if `|cp| <= 50` (and no forced mate), accepts as mutual agreement (`termination = "draw_agreement"`, `result = "1/2-1/2"`); otherwise declines politely (`accepted: false`, keeping the game active).

### 4. Single-file SVG SPA (`src/web_ui.html`)
- Pure HTML/CSS/JS with inline SVG chess pieces (standard Staunton-style glyphs/paths), `#boardFrame` containing `#board`, `#slideLayer`, `#fxLayer` (and ready for `#annotLayer` in Phase 8).
- `previewState`: `{ fen, lastMove, checkSquare, label }` renders any non-live board cleanly with a subtle banner and return-to-live button without touching `game`.
- Promotion picker: compact inline overlay showing Queen / Rook / Bishop / Knight choices when a move matches promotion entries in `legal_moves`, sending the exact 5-character UCI move (e.g. `e7e8q`).
- Plain fallback badge/banner on any coaching card where `fallback === true`, displaying `fallback_reason` clearly.
- Export testable pure UI state helpers (or loadable script block) so `node src/test_web_ui.cjs` exercises board coordinates, promotion detection, generation staleness, fallback rendering, and Saved Games loading without a browser dependency.

## Risks / Trade-offs

- **[Synchronous LLM coaching call inside `/api/move` delaying opponent reply]** → Return the graded move + opponent reply immediately (or run single-move coaching with a bounded helper / separate `/api/coach_move` fetch) — better yet, returning the move + grade + opponent reply promptly and fetching `/api/move/coach` asynchronously (keyed by `(generation, ply)`) keeps board interaction snappy even with slow reasoning models while still guaranteeing plain fallback visibility!
- **[Abandoned games cluttering Saved Games]** → Starting **New Game** while a game has 0 moves reuses/replaces the empty game row rather than cluttering SQLite with empty games; started unfinished games remain cleanly `active` and resumable.
