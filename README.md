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

## Verification

Phase 1 sign-off is the five commands in `AGENTS.md`. Inertia Go tests do not need `public/build`.

```bash
go vet ./...
go test -race ./...
npm run typecheck
npm test
npm run build
```

Install frontend dependencies with `npm ci` before the npm scripts. Go tests use isolated in-memory SQLite and do not require a running LLM.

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
