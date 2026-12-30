# AGENTS.md

Instructions for AI coding agents (Grok Build, Cursor, etc.) and human contributors working on this repository.

## Project Overview

Greenfield single-user local interactive chess teacher and adaptive coaching web application. There are no accounts, login, registration, or a `users` table. Do not add `auth.Session` or a user model.

- **Backend**: Go `1.27+` + [Laravel Go](https://laravel.com/go) (`net/http`, goroutines, built-in SQLite migrations & typed Go models, `log/slog`, `go test -race`).
- **Chess Core & Engine**: `github.com/corentings/chess/v3` (MIT) + Stockfish UCI over Go `os/exec` pipes.
- **LLM Layer**: Laravel Go AI SDK (`go.laravel.com/ai`) wrapped behind our `CoachLLM` interface (supporting Ollama, OpenAI / OpenAI-compatible + reasoning models, and Anthropic + opt-in extended thinking).
- **Frontend**: Inertia + React + TypeScript + Tailwind CSS + Vite, tested with Vitest + React Testing Library + `tsc --noEmit`.
- **Specifications**: All architecture, contracts, scenarios, and phase checklists live under `openspec/` (`openspec/config.yaml`, `openspec/ui-design.md`, and `openspec/changes/<phase>/`).

## Workflow Rules

1. **Work strictly one OpenSpec phase at a time**, following the dependency order in `openspec/config.yaml` (`Phase 0` through `Phase 11`).
2. **Read the phase's full spec before coding**: read `proposal.md`, `design.md`, `tasks.md`, every file under `specs/*/spec.md` for the active phase, and `openspec/ui-design.md` for any phase touching the React UI (Phases 4–11).
3. **Stop after each phase for interactive verification**: complete all tasks and tests for that phase, run the full verification suite, and stop for user review before starting the next phase.
4. **Check bundled Laravel Go docs**: Laravel Go is in beta. Before writing Laravel Go routing, SQLite migration/model, Inertia, or `go.laravel.com/ai` code, inspect the version-matched docs bundled inside the installed Go module cache instead of guessing API signatures from memory.
5. **Keep changes small, idiomatic, and modular**: avoid speculative abstractions not needed by the current phase.
6. **Use the phase delivery skill when implementing**: follow `.cursor/skills/delivering-openspec-phase/SKILL.md` for plan, OpenSpec review, parallel implementation, dispute, fix, and pull request.

## Inviolable Architecture Rules

1. **Go + Stockfish own 100% of chess truth**:
   - All legality checks, move generation, pawn promotions, draw claims, move grading, plan verification, threat extraction, skill rating math, and PGN serialization live exclusively in Go (`corentings/chess/v3` + `AnalysisEngine` / `OpponentEngine`).
   - **Never duplicate chess rules in TypeScript/React.** The frontend renders server-provided FENs, legal-move maps, and replay frames.
2. **The LLM never invents chess facts or mutates the real game**:
   - The LLM only narrates verified facts supplied by Go + Stockfish and calls deterministically validated visual UI actions (`highlight_squares`, `draw_arrows`, `show_line`, `open_fork`).
   - Every LLM response MUST pass deterministic Go verification before reaching the UI (single corrective retry, then deterministic template fallback).
   - Never stream unverified coaching tokens to the user (streaming breaks non-leakage verification).
   - Neither the LLM nor any visual UI tool may ever commit moves on or mutate the real mainline game (`open_fork` always requires an explicit user click).
3. **Strict Socratic non-leakage**:
   - Plan Coaching (`nudge` and `pointer` levels) and default Socratic Plan Chat MUST omit the better/best move from the LLM prompt AND block leaks in the Go verifier.
   - Socratic Hints (levels 1–3) MUST strictly ban **all** top-3 MultiPV moves in SAN/UCI AND **all** top-3 MultiPV destination squares anywhere in the text (even when occupied by an opponent piece, e.g. banning `e5` when `Qxe5` is a top-3 candidate), plus candidate player piece names and descriptive move phrasing. General non-piece safety questions and non-leaking opponent piece mentions are allowed.
4. **100% offline usability with explicit fallback visibility**:
   - Play, Plan mode, Socratic Hints, Plan Chat, Fundamentals Lessons, Adaptive Difficulty, and Post-Game Review MUST all work cleanly with no LLM server running.
   - Whenever any fallback template is returned (offline LLM, timeout, truncation, empty output after `<think>` stripping, or verification failure), return `fallback: true` + concise `fallback_reason`, log a structured warning via `log/slog` (`LogFallback`), and render a plain unmistakable fallback badge/banner in the UI.
5. **Reasoning & thinking model compatibility**:
   - Keep thinking enabled (never send `think: false` to Ollama); strip `<think>...</think>` blocks and Anthropic `thinking` blocks cleanly before verification or display.
   - On OpenAI reasoning models (`o1*`, `o3*`, `o4*`, `gpt-5*`, or `LLM_REASONING_MODEL=1`), send `max_completion_tokens` (not `max_tokens`), omit `temperature`, and forward optional `LLM_REASONING_EFFORT`.
   - On Anthropic with `LLM_ANTHROPIC_THINKING_BUDGET > 0`, enable extended thinking, omit `temperature`, ensure `max_tokens` covers thinking + output budget, and use `output_config.format` JSON schema instead of forced `tool_choice`.
6. **Clean test isolation & git hygiene**:
   - Never touch the user's real SQLite database during tests; use `:memory:` or `t.TempDir()` SQLite databases and `httptest.NewServer` / fake engines so tests run fast and offline.
   - Real Stockfish integration tests MUST auto-skip cleanly only if `stockfish` is unavailable locally, and MUST run in CI (where Stockfish is installed).
   - Never commit `.env`, API keys, local SQLite databases (`*.db`, `*.db-wal`, `*.db-shm`, `.chess-coach/`), or local engine binaries.

## Verification Commands

Run these before marking any phase complete (once Phase 0 scaffold exists):

```bash
go vet ./...
go test -race ./...
npm run typecheck
npm test
npm run build
```
