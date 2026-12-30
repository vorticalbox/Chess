# Proposal: Project Bootstrap, Frontend Test Harness, and CI Pipeline (Phase 0)

## Why

Phases 1–10 assume a working Go 1.27+ Laravel Go module with Inertia + React + TypeScript + Tailwind + Vite, a frontend TypeScript test runner, documented environment configuration, and automated CI running both `go test -race ./...` (including real Stockfish integration tests) and frontend checks. Establishing this minimal greenfield scaffold first in Phase 0 removes setup ambiguity on Day 1 and guarantees every subsequent phase starts from a green local and CI baseline.

## What Changes

- Initialize the greenfield **Laravel Go** project (Go `1.27+`, module `github.com/vorticalbox/chess`) configured with **Inertia + React + TypeScript + Tailwind CSS + Vite**, installing core dependencies (`github.com/corentings/chess/v3` and `go.laravel.com/ai`) cleanly in `go.mod`.
- Establish the frontend TypeScript verification toolchain (**Vitest** + **React Testing Library** + `tsc --noEmit` + Vite production build) with uniform `package.json` scripts (`dev`, `build`, `typecheck`, `test`).
- Wire a minimal starter Inertia page and `GET /api/health` readiness endpoint plus graceful `SIGINT`/`SIGTERM` shutdown hooks so Phase 1–4 services plug in cleanly without re-scaffolding.
- Validate `.env.example` and `.gitignore` coverage (ensuring `.env`, local SQLite database/WAL/SHM files, local engine binaries, and build outputs are never tracked in git).
- Add the GitHub Actions CI workflow running on pushes to `main` and pull requests:
  - Installs **Go 1.27+**, **Node 22+**, and **Stockfish** (`apt-get install -y stockfish`).
  - Runs `go test -race ./...` (exercising both fake-engine unit tests and real-Stockfish integration tests).
  - Runs `npm ci`, `npm run typecheck`, `npm test`, and `npm run build`.

## Capabilities

### New Capabilities

- `project-bootstrap`: Greenfield Laravel Go (Go 1.27+) + Inertia/React/TypeScript/Tailwind/Vite scaffold, Vitest frontend test harness, `.env` configuration contract, graceful shutdown hooks, and GitHub Actions CI pipeline with Stockfish.

### Modified Capabilities

<!-- Existing capabilities remain in in-flight changes prior to archive. -->

## Impact

- **Backend**: Initial Go 1.27+ Laravel Go module, starter Inertia route, `GET /api/health`, graceful shutdown, and smoke test.
- **Frontend**: React + TypeScript + Tailwind + Vite + Vitest + React Testing Library setup with starter smoke test.
- **CI/Tooling**: GitHub Actions CI workflow running Go race-detector tests (with Stockfish) and frontend typecheck/test/build.
- **Docs**: Keep `README.md`, `AGENTS.md`, and `.env.example` aligned with actual local dev and test commands.
- **Out of Scope**: Chess engine UCI logic (Phase 1), `CoachLLM` provider adapter (Phase 2), SQLite schema migrations (Phase 3), and interactive chess board UI (Phase 4).
