# Tasks: Plan Mode (Deterministic Engine Checker and UI)

## 1. Deterministic Plan Checker Engine

- [x] 1.1 Implement `CheckPlan(ctx, analysisEngine, boardCopy, uciMoves, note, nodes)` over `AnalysisEngine`, `ClassifyMove`, and `LineFrames`, enforcing 1–8 plies, legality, and game-over stop, and computing per-player-move grades, `loss_cp`, refutation lines, net material change, and `corentings/chess/v3` punishing-piece facts (`piece`, `from_square`, `was_last_to_move`).
- [x] 1.2 Add predicted opponent-move classification (`forced`, `best`, `reasonable`, `mistake`), best-reply extraction, plan-vs-best-reply evaluation, first break-point selection (tolerant of sound non-#1 moves and setting `opponent_had_better` cleanly when move 1 holds despite a hopeful opponent reply), and deterministic move-by-move plain-English template rendering (`RenderPlanTemplates`).
- [x] 1.3 Add `go test -race` unit tests (with `FakeAnalysisEngine`) and real Stockfish integration tests covering 1-ply plans, >8 plies, illegal moves, game-over stop, punishing-piece facts, `was_last_to_move`, and all 5 real-game Black test positions (`f6, d3, g6` from the `2.Bc4` FEN; `Na5, Qa4, Nxc4`; `c6, Qxc6, bxc6`; `Qxf1+, Kh2, Ng4+`; `Bd3, Qxb7, Qxf1#`), asserting moves, captures, and grades (not fragile exact cp scores).

## 2. Backend HTTP Endpoints

- [x] 2.1 Add `ChessCoachSession.PlanLegalMoves()` (`POST /api/plan/legal`) and `ChessCoachSession.CheckPlan()` (`POST /api/plan/check`) in the Laravel Go backend, validating `generation`, legality, and 1–8 ply bounds, operating strictly on a board copy via `AnalysisEngine`, recording `plan_check` metrics in `CoachStore`, and never mutating active board or history state. Verify with `go test -race` feature tests.

## 3. Play Tab Plan UI and Show Me Replay

- [x] 3.1 Add the **Plan** button, `"Planning"` banner, optional `"What are you trying to do?"` text box, **Undo**, **Done**, and **Cancel** controls, and non-destructive planning board interaction (legal moves for both sides 1–8 plies via `/api/plan/legal`, shared pawn promotion picker, automatic stop on checkmate/stalemate, never calling `/api/move`) to the React + TypeScript Play UI. Verify via frontend TypeScript tests.
- [x] 3.2 Render the move-by-move template verdict card for `/api/plan/check` results in the Play coaching panel and implement **Show me** replay animating the user's line to the break point, playing the refutation, and returning cleanly to the real position. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 5 Verification

- [x] 4.1 Document Plan mode in project documentation.
- [x] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, and confirm Plan mode works end-to-end with no LLM server running before stopping for user review.
