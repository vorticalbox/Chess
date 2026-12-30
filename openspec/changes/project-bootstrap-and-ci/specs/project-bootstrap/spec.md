# Spec Delta: project-bootstrap

## Purpose

Establishes the runnable greenfield Laravel Go (Go 1.27+) + Inertia + React + TypeScript + Tailwind + Vite project scaffold, Vitest frontend test harness, environment configuration contract, graceful shutdown hooks, and GitHub Actions CI workflow with Stockfish so Phases 1–10 build cleanly on a verified baseline.

## ADDED Requirements

### Requirement: Runnable Laravel Go + Inertia + React + TypeScript scaffold
The repository MUST be initialized as a Go `1.27+` Laravel Go module (`github.com/vorticalbox/chess`) with Inertia + React + TypeScript + Tailwind + Vite and core dependencies (`github.com/corentings/chess/v3`, `go.laravel.com/ai`), exposing a starter Inertia page, `GET /api/health` returning HTTP 200 `{ "status": "ok" }`, and graceful `SIGINT`/`SIGTERM` shutdown hooks ready to close engine and SQLite resources cleanly.

#### Scenario: Health endpoint and Go race-detector smoke test pass
- **WHEN** `go test -race ./...` is executed on a fresh checkout
- **THEN** all Go packages compile cleanly and the health & Inertia smoke test passes with zero race warnings

### Requirement: Standardized frontend TypeScript verification scripts
`package.json` MUST define `dev`, `typecheck` (`tsc --noEmit`), `test` (`vitest run` with React Testing Library), and `build` (Vite production build), with at least one passing TypeScript/React component smoke test.

#### Scenario: Frontend typecheck, unit tests, and production build pass
- **WHEN** `npm run typecheck && npm test && npm run build` is executed
- **THEN** TypeScript typechecking, Vitest tests, and the Vite production bundle all succeed with exit code 0

### Requirement: Environment configuration contract and git hygiene
The repository MUST provide `.env.example` documenting all Phase 0–11 environment variables (`APP_ENV`, `APP_URL`, `PORT`, `STOCKFISH`, `CHESS_COACH_DB`, `LLM_API`, `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_TIMEOUT`, `LLM_MAX_TOKENS`, `LLM_REASONING_MODEL`, `LLM_REASONING_EFFORT`, `LLM_ANTHROPIC_THINKING_BUDGET`) and `.gitignore` excluding `.env`, local SQLite files (`*.db`, `*.db-wal`, `*.db-shm`, `.chess-coach/`), `node_modules/`, build outputs, and local engine binaries.

#### Scenario: Local runtime artifacts remain untracked
- **WHEN** a developer creates `.env` and runs the app locally creating a SQLite database with WAL/SHM files
- **THEN** `git status` reports none of those secret or local state files as untracked

### Requirement: Automated GitHub Actions CI with Stockfish
The repository MUST include a GitHub Actions CI workflow triggered on pushes to `main` and pull requests that:
- Sets up Go `1.27+`, installs `stockfish`, and runs `go vet ./...` and `go test -race ./...`.
- Sets up Node `22`, runs `npm ci`, `npm run typecheck`, `npm test`, and `npm run build`.
- Completes cleanly with zero external LLM API keys or live network dependencies during tests.

#### Scenario: Pull request CI validates Go + Stockfish and frontend checks
- **WHEN** a pull request is opened or updated
- **THEN** GitHub Actions runs both the Go race-detector suite (with Stockfish available) and the frontend typecheck/test/build suite automatically
