# Tasks: Local SQLite Persistence for Games, Plans, Chat, Progress, and Learner Profile

## 1. SQLite Migrations, Models, and Store

- [x] 1.1 Define Laravel Go SQLite migrations and typed Go models for `learner_profile`, `games`, `game_branches`, `plan_branches`, `chat_messages`, `coaching_metrics`, and `lesson_progress` with WAL mode, foreign keys, busy timeout, `CHESS_COACH_DB` path override, and isolated in-memory/temp test DB support.
- [x] 1.2 Implement `CoachStore` CRUD and query methods (`LatestActiveGame`, `ListGames`, `LoadGame`, `SaveGame`, mainline/fork `game_branches` with cascading fork deletion, `plan_branches`, `chat_messages`, deterministic `coaching_metrics` with rolling-window queries, `lesson_progress`, and `learner_profile` summaries).

## 2. Unit Tests, Documentation, and Verification

- [x] 2.1 Add thorough `go test -race` tests covering fresh DB creation, idempotent re-migration, isolated test databases, full round-trip persistence across close/reopen using a temporary on-disk database (games, branches, plans, chat messages, metrics, lessons, profile), cascading fork-plan deletion, `LatestActiveGame` selection, and concurrent goroutine writes.
- [x] 2.2 Document `CHESS_COACH_DB` and local SQLite persistence in project documentation.
- [x] 2.3 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm all Phase 0–3 checks pass before stopping for user review.
