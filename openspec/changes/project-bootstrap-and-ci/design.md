# Design: Project Bootstrap, Frontend Test Harness, and CI Pipeline (Phase 0)

## Context

This is Phase 0 of the greenfield Go + Laravel Go chess teaching system. It prepares the repository, local development workflow, frontend test harness, and CI pipeline before Phase 1 (`engine-abstraction`) begins.

## Goals / Non-Goals

**Goals:**
- Follow Laravel Go's idiomatic project layout and consult the bundled version-matched Laravel Go docs inside the installed Go module rather than inventing custom structure or guessing beta APIs.
- Keep local setup to a single copy of `.env.example` -> `.env`, Stockfish on `PATH` (or `STOCKFISH`), and standard `go` / `npm` commands.
- Make CI fast, deterministic, and realistic by installing real `stockfish` in the CI runner so Phases 1 and 5–10 execute their Stockfish benchmark tests automatically on every PR.
- Explicitly scope the runtime as a **single-user local laptop web app** (no auth, no multi-tenant session sharding, clean single-process shutdown).

**Non-Goals:**
- Adding chess gameplay logic, Stockfish UCI code, LLM API calls, or SQLite tables in Phase 0 (handled cleanly in Phases 1–4).
- Adding Docker/Kubernetes or cloud deployment manifests.

## Decisions

### 1. Laravel Go + Inertia + React + TypeScript + Tailwind + Vite scaffold
- Initialize via Laravel Go's standard installer/scaffold targeting Go `1.27+` and module path `github.com/vorticalbox/chess`, with the React + TypeScript + Tailwind + Inertia + Vite frontend stack.
- Add core Go dependencies (`github.com/corentings/chess/v3` and `go.laravel.com/ai`) cleanly so `go mod tidy` and `go test -race ./...` succeed out of the box.
- Wire a lightweight `GET /api/health` endpoint returning `{ "status": "ok" }` and a minimal starter Inertia page confirming end-to-end Laravel Go + Inertia + React + Tailwind rendering.
- Hook `SIGINT`/`SIGTERM` graceful shutdown cleanly at the server entry point so Phases 1 and 3 can register `AnalysisEngine.Close()`, `OpponentEngine.Close()`, and `CoachStore.Close()` without leaking Stockfish child processes or leaving SQLite WAL files uncheckpointed.

### 2. Frontend test & build contract
- Standardize `package.json` scripts so every phase and CI run uses the same commands:
  - `npm run dev` — Vite dev server (paired with Laravel Go dev server)
  - `npm run typecheck` — `tsc --noEmit`
  - `npm test` — `vitest run` (with React Testing Library + `jsdom`)
  - `npm run build` — Vite production bundle for Inertia
- Include one starter component smoke test verifying Vitest + React Testing Library + TypeScript JSX transform work cleanly.

### 3. Configuration & repository hygiene
- Maintain `.env.example` as the canonical reference for all environment variables across Phases 0–11 (`APP_ENV`, `APP_URL`, `PORT`, `STOCKFISH`, `CHESS_COACH_DB`, `LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, `LLM_MAX_TOKENS`, `LLM_REASONING_MODEL`, `LLM_REASONING_EFFORT`, `LLM_ANTHROPIC_THINKING_BUDGET`). Blank `LLM_MODEL` means auto-select the first discovered model.
- Ensure `.gitignore` ignores `.env`, local SQLite files (`*.db`, `*.db-wal`, `*.db-shm`, `.chess-coach/`), `node_modules/`, Vite build artifacts, Go binaries, and local engine executables.

### 4. GitHub Actions CI pipeline
- Trigger on `push` to `main` and all `pull_request` events (`ubuntu-latest`):
  1. **Go backend job**:
     - Checkout repository, set up Go `1.27+` (with Go module cache), install Stockfish (`sudo apt-get update && sudo apt-get install -y stockfish`).
     - Run `go vet ./...` and `go test -race ./...`.
  2. **Frontend job**:
     - Checkout repository, set up Node `22` (with npm cache), run `npm ci`.
     - Run `npm run typecheck`, `npm test`, and `npm run build`.
- Keep all tests offline-safe: CI MUST NOT require any live LLM API keys or external network calls during tests (all LLM tests use `httptest.NewServer` or fakes).

## Risks / Trade-offs

- **[Laravel Go beta API/CLI changes]** → Always inspect the installed Laravel Go CLI help and bundled module docs during Phase 0 execution instead of relying on memorized flags or signatures.
- **[GitHub Actions Ubuntu Stockfish version differences]** → Phase 1's UCI handshake parses `option name UCI_Elo ... min X max Y` dynamically, and Phase 5's benchmark tests assert moves/captures/grades rather than fragile exact centipawn numbers, keeping CI resilient across Stockfish versions.
