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

This is a single-user local app. There is no login, registration, or `users` table. Laravel sessions remain for the starter Inertia page.

The first boot needs migrations because `SESSION_DRIVER=database`. Without the `sessions` table, `GET /` returns HTTP 500. Equivalent migrate commands:

```bash
./chess migrate          # after `go build -o chess .`
laravel migrate          # if the Laravel CLI is installed
```

Replace the placeholder `APP_KEY` with `laravel key:generate --show` (or `go run . key:generate`) before any shared or production use.

## Local persistence

Phase 3 ships the `internal/coachstore` package (`CoachStore`) for local chess teaching state. HTTP auto-resume, Saved Games, and Play wiring land in Phase 4. `.env.example` documents `CHESS_COACH_DB`; leave it at the default unless you want a different coach database path.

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

Until you run `npm run build` or start Vite, Inertia pages render without JavaScript or CSS. For a production-style local run:

```bash
npm run build
go run . serve
```

## LLM provider configuration

Phase 2 ships the `internal/coachllm` adapter (`CoachLLM` over `go.laravel.com/ai`). Play, Plan mode, Socratic Hints, Plan Chat, Lessons, and the coaching UI land in later phases. Those features remain usable offline with no LLM server: callers will use deterministic templates when the provider is missing or fails. Fallback badges in the UI also arrive later; Phase 2 defines the adapter, structured fallback logging, and the `fallback` / `fallback_reason` payload types.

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

Phase 3 sign-off is the five commands in `AGENTS.md`. Inertia Go tests do not need `public/build`. Phase 3 `coachstore` tests and Phase 2 `coachllm` tests run under `go test -race ./...`.

```bash
go vet ./...
go test -race ./...
npm run typecheck
npm test
npm run build
```

Install frontend dependencies with `npm ci` before the npm scripts. Go tests use isolated in-memory or temporary SQLite databases and do not require a running LLM.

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
