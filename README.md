# Chess Coach

A local, single-user interactive chess teacher and adaptive coaching web application built with **Go 1.27+**, **[Laravel Go](https://laravel.com/go)**, **Inertia + React + TypeScript + Tailwind + Vite**, **`github.com/corentings/chess/v3`**, **Stockfish UCI**, and **SQLite**.

> **Core rule:** Stockfish and deterministic Go chess logic own 100% of chess rules, legality checks, evaluation, threat extraction, and skill math. The LLM (`go.laravel.com/ai` wrapped by `CoachLLM`) only puts verified facts into plain English and calls deterministically validated visual board tools — and every feature remains usable offline with no LLM running via labeled deterministic fallback templates.

## Prerequisites (Local Laptop Setup)

- **Go 1.27+** (required by Laravel Go)
- **Node 22+** and `npm`
- **Stockfish** (`brew install stockfish` on macOS, `sudo apt install stockfish` on Ubuntu/Debian, or set `STOCKFISH=/path/to/stockfish`)
- **Optional LLM provider**: local **Ollama**, **OpenAI** (or OpenAI-compatible server like LM Studio / oMLX / OpenRouter), or **Anthropic**

Copy `.env.example` to `.env` to configure Stockfish, local SQLite path, and optional LLM settings.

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
