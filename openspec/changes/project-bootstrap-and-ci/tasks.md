# Tasks: Project Bootstrap, Frontend Test Harness, and CI Pipeline (Phase 0)

## 1. Laravel Go + Inertia + React + TypeScript Scaffold

- [ ] 1.1 Verify local prerequisites (`go version` >= 1.27, `node -v` >= 22, `stockfish` on `PATH` or via `STOCKFISH`), initialize the greenfield Laravel Go project (module `github.com/vorticalbox/chess`) with Inertia + React + TypeScript + Tailwind + Vite, and add `github.com/corentings/chess/v3` and `go.laravel.com/ai` to `go.mod`.
- [ ] 1.2 Add a starter Inertia landing page, `GET /api/health` returning `{ "status": "ok" }`, graceful `SIGINT`/`SIGTERM` shutdown hooks, and a passing `go test -race` smoke test for the health endpoint and Inertia render.

## 2. Frontend Test Harness and Configuration Hygiene

- [ ] 2.1 Configure **Vitest**, **React Testing Library**, `jsdom`, and `package.json` scripts (`dev`, `typecheck`, `test`, `build`), plus a passing starter React/TypeScript smoke test.
- [ ] 2.2 Verify `.env.example` and `.gitignore` cover all Phase 0–10 env vars, local SQLite files, `.env`, local engine binaries, and build artifacts cleanly.

## 3. GitHub Actions CI and Verification

- [ ] 3.1 Add the GitHub Actions CI workflow running Go `1.27+` (`go vet ./...`, `go test -race ./...` with `stockfish` installed via apt) and Node `22` (`npm ci`, `npm run typecheck`, `npm test`, `npm run build`) with zero external LLM API dependencies.
- [ ] 3.2 Update `README.md` with exact local run/test commands discovered during bootstrap, run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm everything passes before stopping for user review.
