# Tasks: Post-Game "Key Moments" Socratic Review

## 1. Go Key Moments Selector and Review Service

- [ ] 1.1 Implement pure Go `KeyMomentsSelector` reading completed `'main'` game branches and persisted `coaching_metrics` from `CoachStore`, filtering human `blunder`/`mistake` plies (excluding `|eval_before| > 800 cp` garbage-time unless a mate swing), spacing up to 3 turning points chronologically, and handling clean 0-moment games gracefully.
- [ ] 1.2 Implement `PostGameReviewService` and Laravel Go routes `GET /api/games/{id}/review` (withholding `best_move` prior to reveal) and `POST /api/games/{id}/review/attempt` (evaluating single-move retries via `AnalysisEngine` + `ClassifyMove` and multi-ply retries via `CheckPlan`, delegating hints to Phase 6's strict `GenerateSocraticHint`, unlocking `Reveal Answer` + `LineFrames` only on explicit request, using `CoachLLM` + verification + 1 retry + labeled deterministic fallback, and never mutating mainline history or adaptive Elo).
- [ ] 1.3 Add `go test -race` unit and feature tests covering moment ranking & spacing, garbage-time filtering, clean 0-moment games, non-nitpicky sound retry acceptance, repeated-blunder feedback, zero best-move/destination-square leakage before reveal, mainline & Elo immutability, and offline no-LLM template continuity.

## 2. React + TypeScript Key Moments Walkthrough UI

- [ ] 2.1 Add **Review Key Moments** entry triggers (post-game summary card + completed Saved Games rows), key-moment markers on the horizontal Top Move Strip, and the interactive Key Moments stepper in the Coach & Chat Rail (`openspec/ui-design.md`) supporting non-destructive board retries (with shared `Q/R/B/N` promotion picker), Plan Mode retry, Socratic **Hint**, **Reveal Answer** + **Show me** replay, **Fork from here**, **Next Moment**, and **Exit Review** (`Esc`).
- [ ] 2.2 Add Vitest/React frontend tests covering moment stepping, direct board retry isolation (never calling `/api/move`), clean-game empty state, Hint / Reveal / Fork actions, `Esc` exit, and plain fallback badge display.

## 3. Documentation and Phase 11 Verification

- [ ] 3.1 Document Post-Game Key Moments Review in project documentation.
- [ ] 3.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, verifying Post-Game Review works end-to-end with and without an LLM running, before stopping for user review.
