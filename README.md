# Chess Coach

A local, single-user interactive chess teacher and adaptive coaching web application built with **Go 1.27+**, **[Laravel Go](https://laravel.com/go)**, **Inertia + React + TypeScript + Tailwind + Vite**, **`github.com/corentings/chess/v3`**, **Stockfish UCI**, and **SQLite**.

> **Core rule:** Stockfish and deterministic Go chess logic own 100% of chess rules, legality checks, evaluation, threat extraction, and skill math. The LLM (`go.laravel.com/ai` wrapped by `CoachLLM`) only puts verified facts into plain English and calls deterministically validated visual board tools — and every feature remains usable offline with no LLM running via labeled deterministic fallback templates.

## Prerequisites (Local Laptop Setup)

- **Go 1.27+** (required by Laravel Go)
- **Node 22+** and `npm`
- **Stockfish** for local play and later-phase engine work:
  - macOS: `brew install stockfish`
  - Ubuntu/Debian: `sudo apt install stockfish`
  - Or set `STOCKFISH=/path/to/stockfish` in `.env`
- **Optional LLM provider**: local **Ollama**, **OpenAI** (or OpenAI-compatible server like LM Studio / oMLX / OpenRouter), or **Anthropic**
- **Optional Laravel CLI**: `curl -fsSL https://laravel.com/install.sh | sh` (commands below also work with `go run .`)

On Debian/Ubuntu, `apt` often installs the binary at `/usr/games/stockfish`, which may not be on `PATH`. If `stockfish` is not on `PATH`, set:

```bash
STOCKFISH=/usr/games/stockfish
```

Phase 1 integration tests run when `FindStockfish` resolves a binary (`explicit` path, `STOCKFISH`, project-root `engines/`, or `PATH`). Locally they skip only when `FindStockfish` cannot resolve a binary. CI must run them.

## Local setup

From the repository root:

```bash
cp .env.example .env
npm ci
go run . migrate
```

Copying `.env.example` is enough to boot: it includes Laravel scaffold keys with local placeholders and the chess variables (`STOCKFISH`, `CHESS_COACH_DB`, `LLM_*`). Laravel listens on `SERVER_PORT` (`.env.example` sets `8080`). `PORT` is reserved for later chess configuration and Laravel Cloud.

This is a single-user local app. There is no login, registration, or `users` table. Laravel sessions back CSRF protection for the Play page and its mutating `/api/*` calls.

The first boot needs migrations because `SESSION_DRIVER=database`. Without the `sessions` table, `GET /` returns HTTP 500. Equivalent migrate commands:

```bash
./chess migrate          # after `go build -o chess .`
laravel migrate          # if the Laravel CLI is installed
```

Replace the placeholder `APP_KEY` with `laravel key:generate --show` (or `go run . key:generate`) before any shared or production use.

## Local persistence

Phase 3 ships the `internal/coachstore` package (`CoachStore`) for local chess teaching state. Phase 4 wires Play, HTTP auto-resume of the latest active game, and Saved Games load against that store. `.env.example` documents `CHESS_COACH_DB`; leave it at the default unless you want a different coach database path.

On server startup, `services.New` opens the coach database and the Play session calls `LatestActiveGame` to resume the most recently updated `active` game (full branches, plans, chat, and merged move-grade coach cards). If none exists, Play starts a new White vs engine game at the beginner level. Restarting the dev server or running `go run . serve` again picks up the same in-progress game from disk.

The app uses two SQLite databases:

| File | Config | Role |
| --- | --- | --- |
| `storage/database.sqlite` | `DATABASE_URL` | Laravel sessions, cache, and jobs |
| `.chess-coach/coach.db` | `CHESS_COACH_DB` | Games, move-tree branches, plans, chat, lessons, learner profile, and coaching metrics |

`CHESS_COACH_DB` defaults to `.chess-coach/coach.db` when unset or blank (see `coachstore.DefaultDBPath` and `.env.example`). Relative paths resolve against the application base path. The `.chess-coach/` directory is gitignored, along with `*.db`, `*.db-wal`, `*.db-shm`, and the matching `*.sqlite*` sidecar names. File databases run in WAL mode, so a live `coach.db` may also create `coach.db-wal` and `coach.db-shm` next to it. Those sidecar files stay local.

Laravel `go run . migrate` (and `migrate:fresh`) apply framework migrations on `DATABASE_URL` only. Coach schema is applied on the first `coachstore.Open` (or `OpenFromEnv`) call: the store creates the parent directory, opens its own SQLite pool, and runs `internal/coachstore/migrations`. Running `migrate:fresh` on the app database resets Laravel sessions, cache, and jobs and leaves `coach.db` unchanged.

`games.status` uses three values:

- `active` — unfinished, resumable games. `LatestActiveGame` selects only this status. v1 keeps unfinished games `active`.
- `completed` — finished games (checkmate, draw, resign, and the other documented terminations).
- `abandoned` — reserved for later use. v1 does not write this status. `CoachStore` still persists the value if a caller supplies it. `LatestActiveGame` ignores it, and profile counts exclude it from both active and completed totals.

Package tests open `:memory:` or `t.TempDir()` databases and never touch `.chess-coach/coach.db` or `storage/database.sqlite`. Never commit `*.db` files, WAL sidecars, or the `.chess-coach/` directory.

## Run the app

Development (Air reload for the Go server and queue worker, plus Vite):

```bash
npm run dev
```

Then open [http://127.0.0.1:8080](http://127.0.0.1:8080). Health checks: `GET /api/health` returns `{"status":"ok"}`; Laravel’s built-in probe is `GET /up`.

If the Laravel CLI is installed, `laravel dev` starts the same development processes.

To run the pieces separately:

```bash
go run . serve
# in a second terminal:
npm run dev:vite
```

`go run .` with no subcommand also serves, using `SERVER_HOST` and `SERVER_PORT` from `.env`.

`.env.example` sets `SERVER_HOST=127.0.0.1`. Keep Play on loopback for local development; do not bind the app to `0.0.0.0`.

Until you run `npm run build` or start Vite, Inertia pages render without JavaScript or CSS. For a production-style local run:

```bash
npm run build
go run . serve
```

## Core Play (Phase 4)

`GET /` renders the Inertia **Play** page. The first paint uses the same full status snapshot as `GET /api/status`: live FEN, `legal_moves`, `generation`, history frames (with per-frame material), merged coach cards, game metadata, difficulty and model lists, and read-only runtime fields for the settings popover. React hydrates from those InitialProps; the board is playable without waiting on a second status fetch.

Play JSON routes live on the **web** middleware group under `/api` (session + CSRF). Stateless health/version probes remain on the separate API router (`GET /api/health`, `GET /api/version`).

| Method | Path | Role |
| --- | --- | --- |
| `GET` | `/api/status` | Full play snapshot |
| `GET` | `/api/games` | Saved games list |
| `GET` | `/api/profile` | Learner profile summary + optional runtime fields |
| `GET` | `/api/pgn` | PGN text export (mainline plus playable forks and saved plan variations, Phase 8) |
| `POST` | `/api/new_game` | New game (White or Black + level) |
| `POST` | `/api/model` | Switch coach LLM model |
| `POST` | `/api/level` | Change active game difficulty preset |
| `POST` | `/api/move` | Human move (grade + opponent reply) |
| `POST` | `/api/move/coach` | Grounded move commentary (async) |
| `POST` | `/api/undo` | Undo last human/engine ply pair when applicable |
| `POST` | `/api/resign` | Resign active game |
| `POST` | `/api/draw` | Draw claims and mutual agreement |
| `POST` | `/api/games/load` | Load a saved game |
| `POST` | `/api/plan/legal` | Planning-board legal map, SAN list, server `material`, `is_game_over`, and termination strings (same mapping as live play: `checkmate`, `stalemate`, `insufficient_material`, `threefold`, `fifty_move`) |
| `POST` | `/api/plan/check` | Deterministic plan verdict (`plan_id`, move-by-move template strings, **Show me** replay frames); does not mutate the live game |
| `POST` | `/api/plan/coach` | Progressive plan coaching for a cached `plan_id` at `nudge`, `pointer`, or `answer`; session `generation` required |
| `POST` | `/api/hint` | Socratic hint on the **live** FEN (`level` 1–3) or `reveal_answer` to show the best move; session `generation` required |
| `POST` | `/api/plan/chat` | Multi-turn plan coaching chat on the live position (`generation`, `fen`, `message`, optional `model`, optional `reveal_answer`); does not mutate the board |
| `POST` | `/api/branch/fork` | Create a playable sandbox fork (`generation`, required `parent_branch_id`, global `ply_index`, optional `label`, optional `seed_moves` as SAN or UCI) |
| `POST` | `/api/branch/switch` | Switch the live board to `main` or an existing fork (`generation`, `branch_id`) |
| `POST` | `/api/branch/delete` | Delete a sandbox fork and its descendants (`generation`, `branch_id`); cannot delete `main` |

### Play controls

- **New Game** — pick White or Black and a difficulty level; Stockfish plays first when you are Black.
- **Undo** — pops the last human move and the engine reply when both exist; disabled until you have at least one ply on the mainline.
- **Flip** — orients the board from the other side without changing the game.
- **Resign** and **Draw** — active-game only; draw follows engine-backed claims and Stockfish-gated mutual agreement.
- **Saved Games** — list and load games from `CHESS_COACH_DB`.
- **Difficulty** — header preset selector (`POST /api/level`); **Model** — header LLM model selector (`POST /api/model`).
- **Eval** toggle — board eval bar; **off by default** (preference stored in `localStorage`).
- **Audio mute** — Web Audio move cues; preference stored in `localStorage`.
- **Settings** gear — read-only popover with server fields only: `stockfish_path`, `stockfish_found`, `coach_db_path`, `llm_api`, and the active `model` (no client-side probing).
- **Copy / Download PGN** — export from `GET /api/pgn`.
- **Promotion picker** — choose queen, rook, bishop, or knight when the legal-move map requires promotion.
- **Plan** — on your turn, sketch a 1–8 ply line for both sides on a non-destructive planning board (see [Plan mode (Phase 5)](#plan-mode-phase-5)).
- **Hint** — on the Play footer, request progressive Socratic hints on the live position (see [Plan coaching and Socratic hints (Phase 6)](#plan-coaching-and-socratic-hints-phase-6)); disabled while Plan mode is active.

Past moves across the top support click-to-preview with a “Back to live” control, saved-plan indicators from Phase 7, and playable-fork markers from Phase 8 (see below). The coach rail shows plan verdict and plan-coach steps, Socratic hint cards, merged move-grade commentary, and beside it a scrollable **plan chat** log — each with plain **fallback** badges when templates are used. Plan-coach and hint cards restore from `status.chat` on resume (distinct from ply-keyed `coaching_cards` and from plan-chat bubbles).

### Header chrome (through Phase 8)

The header shows **Play** (active) and **Learn** (visible and disabled until Phase 9). Through Phase 8 you also have the difficulty selector, Model, Games, Eval, Audio, settings gear, New Game, Undo, Flip, Resign, Draw, Copy/Download PGN, **Plan**, and **Hint** on the Play tab, plus a sticky plan-chat composer in the coach column and the Move & Fork popover. Adaptive difficulty and **Review Key Moments** land in later phases.

### CSRF on local HTTP

Browsers do not send `Sec-Fetch-Site` over plain `http://127.0.0.1`, so CSRF cannot rely on that header alone. `resources/views/app.html` exposes `<meta name="csrf-token" content="{{csrfToken}}">`. Play’s mutating `fetch` POSTs use `credentials: "same-origin"` and send `X-CSRF-TOKEN` from that meta tag on every request.

### Play without an LLM

Core play (moves, grading, opponent replies, resign, draw, undo, Saved Games, PGN) does not require a running LLM. Move coaching calls `POST /api/move/coach`; when the provider is offline, times out, or fails verification, the API returns deterministic template text with `fallback: true` and a concise `fallback_reason`, logs a structured warning via `log/slog`, and the UI shows an unmistakable fallback badge. **Plan mode** works fully offline with no LLM: `POST /api/plan/legal` and `POST /api/plan/check` use deterministic Go + Stockfish templates only. **Plan coaching** (`POST /api/plan/coach`), **Socratic hints** (`POST /api/hint`), and **plan chat** (`POST /api/plan/chat`) also work offline: each surface uses deterministic templates, still verified in Go where applicable, with `fallback: true` and `fallback_reason` when the LLM is missing or after verification retry exhaustion. **Lessons** and other Phase 9+ surfaces are not in the app yet.

## Plan mode (Phase 5)

On your turn, **Plan** opens a non-destructive sandbox on top of the live position. Sketch what you expect both sides to play (1–8 half-moves), optionally describe your idea in **What are you trying to do?**, then press **Done**. The server returns move-by-move template verdicts (no LLM). **Show me** animates your line on the preview layer, pauses at the break point, plays the refutation, then returns to the real board. **Cancel** or leaving Plan discards the sketch without touching mainline FEN, history, `generation`, or Stockfish opponent replies.

1. **Plan** — enter planning mode when the server allows it (`can_plan` on the status snapshot; active game, human to move on the live board).
2. **Sketch** — drag pieces on the planning board for both colors, up to eight plies. Stepping calls `POST /api/plan/legal` with the current UCI prefix and session `generation`; the response supplies FEN, `legal_moves`, parallel `san_list`, server-computed `material` (including captured strips), `is_game_over`, and `termination` when the planning line ends. Playback stops automatically at checkmate, stalemate, or a draw claim on the planning board. **Undo** inside Plan walks back one half-move in the sketch only. Reuse the promotion picker when required.
3. **Optional note** — free-text intent (trimmed, max 2000 characters) stored with the check result and metrics only.
4. **Done** — `POST /api/plan/check` with `generation`, the full UCI list (1–8 moves; first move must be your color), and optional `note`. Verdicts are plain-English templates from Go; response includes `plan_id`, `holds`, break metadata, `move_verdicts`, and `show_me` frame arrays for replay.
5. **Show me** — client-side replay from `show_me.plan_frames` and `show_me.refutation_frames`; any interaction during replay cancels back to the live position.

Plan JSON routes use the same **web** group CSRF rules as other Play POSTs: `credentials: "same-origin"` and `X-CSRF-TOKEN` from the page meta tag.

## Plan coaching and Socratic hints (Phase 6)

Phase 6 adds two Socratic surfaces on top of Phase 4–5 chess truth: progressive **plan coaching** after a plan check, and a standalone **Hint** control on the live game. Go + Stockfish supply every fact; the LLM only narrates verified payloads. Responses are **not streamed** — the server buffers the full reply, runs deterministic verification, then returns JSON. On verification failure the server retries the LLM **once** with the errors attached; if both attempts fail, it falls back to a labeled template (`fallback: true`, `fallback_reason`, structured `LogFallback` warning) before anything reaches the UI.

### Progressive plan coaching

After `POST /api/plan/check` returns a `plan_id`, the plan verdict card offers three user-triggered steps — **Nudge**, **Pointer**, and **Answer**. Each click calls `POST /api/plan/coach` with the current session `generation`, that `plan_id`, and `level` set to `nudge`, `pointer`, or `answer` (optional `model` overrides the session model).

| Level | Better move in LLM prompt | User-facing goal |
| --- | --- | --- |
| **Nudge** | Withheld | Warm correction without naming the improvement |
| **Pointer** | Withheld | Sharper direction, still no spoiler move |
| **Answer** | Included | Names the better move and takeaway habit |

`VerifyPlanOutput` blocks leaks at **Nudge** and **Pointer** (SAN, UCI, and equivalent phrasing) even if the model improvises. Offline or failed LLM paths use **per-level** `RenderPlanStepTemplate` text from Phase 5 plan-check facts — not the Phase 5 verdict `summary` — with the same verification where applicable. Successful **Answer** responses set `allow_answer: true` on the JSON and status snapshot. Coach steps stack in the rail and persist to `chat_messages` for resume.

### Socratic Hint (Play footer)

**Hint** lives on the Play footer (not in the header). It is **disabled while Plan mode is active**, when the game is inactive, or while the session is busy. Repeated **Hint** clicks advance levels 1 → 2 → 3 on the **current live FEN** via `POST /api/hint` with `generation` and `level` (1–3). A separate **Show me the answer** control posts `reveal_answer: true` (no `level`); the response includes the best move in plain English plus `best_san` / `best_uci` and sets `allow_answer: true`.

`VerifySocraticHint` enforces **strict zero-leakage** before display: all top-3 MultiPV moves in notation, **all** top-3 destination squares anywhere in the text, candidate **player** piece names to move, and descriptive move phrasing are rejected. General safety questions and opponent piece mentions without banned squares are allowed. Hint level resets to 0 when `generation` or live FEN changes (move, undo, new game, load).

Neither plan coaching nor hints mutate the mainline game or planning sandbox FEN.

### Phase 6 API notes

`POST /api/plan/coach` — body: `generation`, `plan_id`, `level` (`nudge` \| `pointer` \| `answer`), optional `model`. Response: `content`, `fallback`, `fallback_reason`, `attempts`, `allow_answer` (true after **Answer**).

`POST /api/hint` — body: `generation`, `level` (1–3 when `reveal_answer` is false), optional `reveal_answer`, optional `model`. Hint response: `content`, `level`, `max_level` (3), `fallback`, `fallback_reason`, `attempts`, `allow_answer`. Reveal response: `reveal_answer: true`, `content`, `best_san`, `best_uci`, `allow_answer: true`.

Stale `generation`, unknown `plan_id`, invalid level, or completed-game errors match the same patterns as other Play POSTs.

## Plan conversation and saved plan branches (Phase 7)

Phase 7 adds a **side-by-side plan chat** beside the board, **SQLite persistence** for chat and checked plans, and **PGN export** that includes saved plan lines as variations or leaf comments. Go + Stockfish still own every chess fact; chat never commits moves on the live game. There is still **no login**, **no users table**, and **no accounts** — the same single-user local Laravel session backs CSRF on all mutating Play `/api/*` routes, including `POST /api/plan/chat`.

### Plan chat (`POST /api/plan/chat`)

Send messages with the live session `generation`, current `fen`, trimmed `message` (required, max 4000 characters), optional `model`, and optional `reveal_answer` (or use the UI’s explicit **Ask for best move** helper on the next send). The server rejects stale `generation` or a `fen` that does not match the live board (HTTP 400), and rejects chat on completed games (HTTP 409) like other coaching POSTs.

On each accepted turn the server persists a `user` row and then a `coach` row in `chat_messages`, appends them to `status.chat` on the next status refresh, and returns JSON only (not a full status snapshot):

`content`, `fallback`, `fallback_reason`, `attempts`, `allow_answer`.

After a successful POST, the client refreshes status so the scrollable log shows persisted user/coach bubbles, **fallback** badges when `fallback: true`, and any position-change **dividers**. Plan-chat rows are distinct from plan-coach and Socratic hint cards in the rail (those stay structured cards; chat shows `user`, `divider`, and coach replies tagged as plan chat).

Responses are **not streamed** — the server buffers the full reply, runs deterministic verification, then returns JSON. On verification failure the server retries the LLM **once** with errors attached; if both attempts fail, it falls back to a labeled template (`fallback: true`, `fallback_reason`, structured `LogFallback` warning) before anything reaches the UI. The same pattern applies when no LLM is configured or reachable.

**Socratic default:** Unless the player has already unlocked **Answer** for that plan/position, posts `reveal_answer: true`, or uses phrasing that explicitly asks for the best move, the backend withholds the better/best move from the chat LLM prompt and rejects replies that leak it (mirroring Phase 6 nudge/pointer rules). A successful reveal sets `allow_answer: true` on the response.

**Stockfish-checked suggestions in chat:** When the message contains an unambiguous concrete move or 1–8 ply line (SAN or UCI), the server evaluates it on a **copy** of the live board via deterministic `plancheck` + `AnalysisEngine` before calling the LLM. That path **does not** call `POST /api/plan/check`, **does not** append a saved plan to `status.plans`, and **does not** change the live FEN. Illegal moves get a deterministic “not legal here” reply without guessing. **Ambiguous** wording (vague piece references, undifferentiated SAN when two pieces reach the same square, and similar cases) gets a deterministic reply to sketch the idea in **Plan** mode — **no LLM guess**.

Conceptual follow-ups (for example narrating a move you already made) are coached from verified position and active checked-plan facts only, without treating past-tense prose as a new line to check.

**Chat context and dividers:** The LLM prompt includes at most the last **8** user/coach turns for the current `(branch_id, fen)` window. When the real position changes (human move plus engine reply, or **Undo**), the server persists one muted **Position changed — new chat context** divider, clears the in-memory window, and keeps older messages visible above the divider. Load/resume restores the full visible log from SQLite. Level/model switches, resign, or draw with an unchanged FEN clear the active window without writing a divider.

### Saved plan branches

Every successful `POST /api/plan/check` persists a row in `plan_branches` anchored to `(game_id, branch_id, ply_index)` with moves, optional note, full verdict JSON, and `start_fen` set to the **live anchor FEN at that ply** (the clicked ply’s position — not the branch-root start). A game keeps at most **50** saved plans; saving a 51st drops the oldest. **Undo** trims plans (and future chat rows) with `ply_index` beyond the restored length. **New Game** starts a fresh game row; earlier games’ plans remain in SQLite.

On the Top Move Strip, plies with saved plans show an amber marker. Opening a move’s inspect popover lists those plans, **Back to live**, note snippets, readonly verdict, and **Show me** replay starting from the plan’s `start_fen` on the preview layer without mutating the live game.

### PGN export with plan variations

`GET /api/pgn` and Copy/Download PGN include mainline play plus saved plans: mid-game plans attach as standard PGN variations `( ... )` with sanitized `{ ... }` comments for note and verdict; plans anchored at the current leaf (no further real move) record as comments on the leaf node without promoting planned moves into the mainline.

### Phase 7 API notes

`POST /api/plan/chat` — body: `generation`, `fen`, `message`, optional `model`, optional `reveal_answer`. Response: `content`, `fallback`, `fallback_reason`, `attempts`, `allow_answer`. Cross-site POSTs without a valid CSRF token are rejected like other Play mutating routes (`credentials: "same-origin"` and `X-CSRF-TOKEN` from the page meta tag).

## Playable move tree and coach visual tools (Phase 8)

Phase 8 upgrades Play history into a SQLite-persisted playable move tree and gives the coach validated visual board tools. Go + Stockfish still own every chess fact. Visual tools never commit moves on the live game. `open_fork` only renders a **Try this fork** button; the board switches after an explicit click.

### Forking from the Top Move Strip

Clicking any move still previews that ply and now always opens the **Move & Fork** popover, including plies with no saved plans. **Fork from here** posts `POST /api/branch/fork` with the clicked pill’s `parent_branch_id` and global `ply_index`, an optional short label, and optional seed moves. Nested forks from an existing fork are allowed. A game keeps at most **20** non-main forks; the 21st request returns HTTP 400 with `at most 20 forks per game`.

Plies that already have forks show a compact `⑂` count. Existing forks at that ply appear as clickable pills with a delete `×`. While a sandbox fork is active, the strip becomes a single-row breadcrumb: muted prefix `1..fork_ply`, the active fork chip/switcher, **Return to Mainline**, then post-fork moves. An indigo **SANDBOX FORK — NOT MAIN GAME** banner sits above the board.

Undo inside a fork stops at `fork_ply` and never rewinds the mainline. Completing, resigning, or drawing a sandbox fork marks that fork finished (`sandbox_finished`) and does **not** change `games.status` / `result` / `termination` or `estimated_elo`. Further moves, undo, plan, hint, chat, resign, and draw on that finished sandbox return HTTP 409. **Return to Mainline** stays available and restores the unfinished mainline.

Every fork, switch, and delete bumps `generation`, clears the in-memory chat window, and persists a divider distinct from `Position changed — new chat context`:

- fork or switch onto a sandbox: `Switched to fork "<label>" — new chat context`
- return to mainline: `Returned to mainline — new chat context`
- delete: `Deleted fork "<label>" — new chat context` (plus `returned to mainline` when the deleted fork was active)

Deleting a fork recursively removes descendant forks and their fork-anchored `plan_branches`. `main` cannot be deleted. Restart / `POST /api/games/load` restore the mainline and every fork from SQLite.

`GET /api/pgn` now serializes the mainline together with playable forks and saved plans, including plans anchored inside a fork, as nested PGN variations with `{label}` comments.

### Coach visual tools

`CoachLLM.Chat()` now forwards the four visual tools through `go.laravel.com/ai` for `ollama`, `openai`, and `anthropic`. Anthropic extended thinking uses automatic tool choice and never sends forced `tool_choice`.

| Tool | Caps | UI behavior |
| --- | --- | --- |
| `highlight_squares` | 4 squares | Auto-renders immediately |
| `draw_arrows` | 3 arrows, `from != to` | Auto-renders immediately |
| `show_line` | 8 legal plies | Auto-animates once on the preview board; step / **Replay on board** stay on the message |
| `open_fork` | 4 SAN seed moves | Renders **Try this fork: \<label\>**; click posts `/api/branch/fork` |

Go validates every tool on a cloned position before it reaches the UI. Illegal `show_line` sequences are dropped and logged. Socratic modes (`allow_answer=false`) strip arrows, highlights, lines, and unmentioned `open_fork` seeds that would reveal a hidden best move. Hint visuals also obey the Phase 6 ban on all top-3 destination squares and candidate origin squares, including occupied destinations such as `e5` when `Qxe5` is a top-3 candidate. Stripped visuals log `coach_ui_socratic_strip`.

Persisted chat rows keep the existing `kind` / `level` / `plan_id` metadata and add a sibling `visual_actions` array. HTTP responses return the same objects as `ui_actions`. Legacy raw JSON arrays still parse as visuals and are not treated as move-coach cards.

**Clear marks** in the board zone removes highlights and arrows without changing the live position. Marks also clear on move, branch switch, new reply, or generation change. `show_line` cancels on board pointerdown, Plan, Undo, or branch switch and returns to the live position.

When no LLM is running, or a model returns no usable tools, plan chat, plan coach, and hint still attach deterministic threat marks and refutation frames from verified facts (for example `Ng4+` punished from `h3`). Those responses keep `fallback: true`, a concise `fallback_reason`, structured `LogFallback`, and the UI fallback badge.

### Phase 8 API notes

`POST /api/branch/fork` — body: `generation`, required `parent_branch_id`, `ply_index`, optional `label`, optional `seed_moves` (SAN or UCI; persisted as UCI). Success returns the full status snapshot.

`POST /api/branch/switch` — body: `generation`, `branch_id`.

`POST /api/branch/delete` — body: `generation`, `branch_id`.

`POST /api/plan/chat`, `POST /api/plan/coach`, and `POST /api/hint` now also return `ui_actions`. Cross-site POSTs without a valid CSRF token are rejected like other Play mutating routes.

## LLM provider configuration

Phase 2 ships the `internal/coachllm` adapter (`CoachLLM` over `go.laravel.com/ai`). Phase 4 uses it for grounded move commentary on Play. Phase 5 **Plan** check does not call the LLM. Phase 6 adds non-streaming **plan coaching** and **Socratic hints** (each with Go verification, one retry, then templates). Phase 7 adds non-streaming **plan chat** with the same verification and fallback pattern. Phase 8 adds cross-provider visual tool calling and still keeps Play usable offline: missing tools or a missing provider attach deterministic `ui_actions` with `fallback: true` and `fallback_reason`. **Lessons** and other Phase 9+ conversational surfaces land later.

Copy values into `.env` (see `.env.example`). Supported `LLM_API` values are `ollama`, `openai`, and `anthropic`. Any other value is rejected at configuration load.

| Variable | Default | Role |
| --- | --- | --- |
| `LLM_API` | `ollama` | Provider: `ollama`, `openai`, or `anthropic` |
| `LLM_BASE_URL` | per provider (below) | Host origin, with or without a trailing `/v1`. Blank selects the provider default |
| `LLM_API_KEY` | empty | Unused for local Ollama. Bearer token for OpenAI / OpenAI-compatible. `x-api-key` for Anthropic |
| `LLM_MODEL` | empty | Default model. Blank uses the first `ListModels()` name; if discovery also fails, the default stays empty |
| `LLM_TIMEOUT` | `180` | Per-request timeout in seconds |
| `LLM_MAX_TOKENS` | unset | Optional positive integer that overrides the caller output budget (caller default `512`) |
| `LLM_REASONING_MODEL` | unset | Set to `1` to force OpenAI reasoning-model wire rules on custom model names |
| `LLM_REASONING_EFFORT` | unset | Optional `low`, `medium`, or `high` for OpenAI reasoning models |
| `LLM_ANTHROPIC_THINKING_BUDGET` | unset | Optional positive integer enabling Anthropic extended thinking |

When `LLM_BASE_URL` is blank:

- `ollama` → `http://127.0.0.1:11434`
- `openai` → `https://api.openai.com`
- `anthropic` → `https://api.anthropic.com`

OpenAI and Ollama bases may omit or include `/v1`. The adapter always posts Chat Completions to `/v1/chat/completions` and lists models at `/v1/models` without doubling `/v1`. Anthropic Chat uses `/v1/messages` whether the origin already ends in `/v1` or not.

CoachLLM bypasses HTTP proxies for loopback hosts (`127.0.0.1`, `localhost`, `::1`) in process. Setting `NO_PROXY` is optional operator hygiene; it is not required for local Ollama, oMLX, LM Studio, or vLLM.

Thinking stays enabled. The adapter never sends Ollama `think: false`. `<think>` blocks and Anthropic `thinking` content blocks are stripped from `Content` before later verification or display.

Later coaching callers log fallbacks with `LogFallback(logger, mode, model, reason)`. Truncation and empty stripped replies should use `LogFallbackUsage(..., evalCount, promptEvalCount)` so the structured warning includes token counts when they are available.

### Ollama (default)

Unset `LLM_*` variables already target local Ollama. Optional `LLM_MODEL` pins a pulled model; leave it blank to auto-select the first discovered model.

```bash
LLM_API=ollama
LLM_BASE_URL=http://127.0.0.1:11434
LLM_MODEL=qwen3:8b
LLM_TIMEOUT=180
```

### OpenAI

A blank `LLM_BASE_URL` defaults to `https://api.openai.com`. The base may omit or include `/v1`.

```bash
LLM_API=openai
LLM_BASE_URL=https://api.openai.com
LLM_API_KEY=sk-your-openai-key
LLM_MODEL=gpt-4o-mini
LLM_TIMEOUT=180
```

### OpenAI reasoning models

Models named `o1*`, `o3*`, `o4*`, or `gpt-5*` automatically send `max_completion_tokens`, omit `temperature`, and forward `LLM_REASONING_EFFORT` when set. Use `LLM_REASONING_MODEL=1` for a custom or proxied reasoning model name. Raise `LLM_MAX_TOKENS` so thinking does not consume the whole output budget.

```bash
LLM_API=openai
LLM_BASE_URL=https://api.openai.com
LLM_API_KEY=sk-your-openai-key
LLM_MODEL=o3
# LLM_MODEL=gpt-5-mini
LLM_REASONING_MODEL=1
LLM_REASONING_EFFORT=medium
LLM_MAX_TOKENS=8192
LLM_TIMEOUT=180
```

### OpenAI-compatible servers (oMLX, LM Studio, vLLM)

Keep `LLM_API=openai`. Point `LLM_BASE_URL` at the local server, with or without `/v1`. An empty or dummy key is fine when the server does not check authentication. Typical ports: oMLX / LM Studio `1234`, vLLM `8000`.

```bash
LLM_API=openai
LLM_BASE_URL=http://127.0.0.1:1234
# LLM_BASE_URL=http://127.0.0.1:1234/v1
LLM_API_KEY=dummy
LLM_MODEL=local-model
LLM_TIMEOUT=180
```

### Anthropic

A blank `LLM_BASE_URL` defaults to `https://api.anthropic.com`. Leave `LLM_ANTHROPIC_THINKING_BUDGET` blank for standard mode.

```bash
LLM_API=anthropic
LLM_BASE_URL=https://api.anthropic.com
LLM_API_KEY=sk-ant-your-anthropic-key
LLM_MODEL=claude-sonnet-4-6
LLM_TIMEOUT=180
```

### Anthropic extended thinking

Set a positive `LLM_ANTHROPIC_THINKING_BUDGET` and raise `LLM_MAX_TOKENS` above that budget so the reply is not truncated. The adapter omits `temperature`, enables `thinking` with the configured budget, and keeps `max_tokens` greater than the budget.

```bash
LLM_API=anthropic
LLM_BASE_URL=https://api.anthropic.com
LLM_API_KEY=sk-ant-your-anthropic-key
LLM_MODEL=claude-sonnet-4-6
LLM_ANTHROPIC_THINKING_BUDGET=2048
LLM_MAX_TOKENS=8192
LLM_TIMEOUT=180
```

## Verification

Phase sign-off (through Phase 8) is the five commands in `AGENTS.md`. Inertia Go tests do not need `public/build`.

```bash
go vet ./...
go test -race ./...
npm run typecheck
npm test
npm run build
```

Install frontend dependencies with `npm ci` before the npm scripts. Go tests do not require a running LLM.

**Test database isolation:** Laravel feature tests set `DATABASE_URL=sqlite::memory:` for the framework database. Play feature tests set `CHESS_COACH_DB=:memory:` (the literal string `coachstore` expects — not `sqlite::memory:`). Never leave `CHESS_COACH_DB` unset in tests, because that falls back to `.chess-coach/coach.db`. Resume-across-restart tests may use a `t.TempDir()` file path instead. Package and feature tests never touch your real `coach.db` or `storage/database.sqlite`.

Real Stockfish integration tests skip locally only when `FindStockfish` cannot resolve a binary. CI must run them. On Debian/Ubuntu, if `stockfish` is not on `PATH`, set `STOCKFISH=/usr/games/stockfish` before `go test -race ./...`.

## OpenSpec Implementation Roadmap

All specifications live under `openspec/` (`openspec/config.yaml` and `openspec/changes/`). Build strictly one phase at a time in dependency order and verify before moving to the next:

| Phase | Change | Summary |
| --- | --- | --- |
| **0** | `project-bootstrap-and-ci` | Laravel Go + Inertia/React/TS/Tailwind/Vite scaffold, Vitest harness, graceful shutdown, and GitHub Actions CI with Stockfish |
| **1** | `engine-abstraction` | Concurrency-safe `AnalysisEngine` & `OpponentEngine` Go interfaces, Stockfish UCI client, `ClassifyMove`, `LineFrames`, attacker/defender helpers, test doubles |
| **2** | `multi-provider-llm-support` | `CoachLLM` over `go.laravel.com/ai` (Ollama, OpenAI + reasoning models, Anthropic + extended thinking), `<think>` stripping, explicit fallback visibility |
| **3** | `sqlite-persistence` | Local SQLite schema migrations & `CoachStore` (games, move trees, plans, chat messages, lessons, learner profile, coaching metrics) |
| **4** | `core-play-app` | Runnable Play app with interactive SVG board, move grading & grounded coaching, promotion picker, Resign/Draw, auto-resume, Saved Games, PGN export |
| **5** | `plan-mode-engine` | Non-destructive 1–8 ply Plan mode sandbox, deterministic `CheckPlan`, and **Show me** refutation replay |
| **6** | `plan-coach-and-socratic-hints` | Progressive Plan coaching (**Nudge → Pointer → Answer**), MultiPV-3 + null-move Socratic **Hint**, strict zero-leakage Go verifiers |
| **7** | `plan-conversation-and-branches` | Side-by-side Socratic Plan chat (Stockfish-verified move suggestions, ambiguity refusal, SQLite history), saved plan branches, PGN variations |
| **8** | `game-forking-and-coach-ui-tools` | Playable Move History tree (**Fork from here**) + validated visual board tools (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`) |
| **9** | `chess-fundamentals-onboarding` | 11-lesson White-to-move interactive fundamentals curriculum (animated En Passant, promotion picker, optional skip skill-band picker) |
| **10** | `adaptive-skill-coaching` | Deterministic Elo/RD skill estimation (completed games), 600–2400+ dynamic Stockfish stretch ladder, and personalized Learner Focus Profile |
| **11** | `post-game-key-moments-review` | Post-game Socratic walkthrough of up to 3 turning points from completed games (retry on board, Hint, Reveal + Show me, Fork from here) |

See `AGENTS.md` for coding agent and verification rules.
