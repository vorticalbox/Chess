# Tasks: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## 1. Plan Coaching Prompts, Verifier, and Templates

- [x] 1.1 Implement `BuildPlanCoachPrompt(planResult, level)` for `nudge`, `pointer`, and `answer` (structurally omitting the better move from `nudge` and `pointer`, and explicitly instructing never to invent a motive when `note` is empty), plus deterministic per-level templates (`RenderPlanStepTemplate`).
- [x] 1.2 Implement `VerifyPlanOutput(planResult, level, text)` and `CoachPlan()` (calling `CoachLLM.Chat()`, single retry on failure, `LogFallback()` warning, labeled fallback to template), validating mentioned moves, squares, and captures against supplied facts/boards and blocking better-move leaks at `nudge`/`pointer`. Verify with `go test -race` unit tests.

## 2. Reworked Socratic Hint Engine and Strict Zero-Leakage Verifier

- [x] 2.1 Implement deterministic threat extraction (`ExtractThreatFacts` using move history, hanging-piece detection via `corentings/chess/v3`, and `AnalysisEngine.NullMoveThreat()`) and MultiPV-3 collection (`ComputeSocraticHintData` via `AnalysisEngine.TopMoves(ctx, pos, 3, ...)`).
- [x] 2.2 Implement Socratic hint prompt construction (levels 1–3 prioritizing immediate danger, shared MultiPV-3 idea, or single-good-move problem), strict `VerifySocraticHint()` (forbidding all 3 MultiPV moves in SAN/UCI, ALL top-3 destination squares even for enemy-occupied squares, candidate player piece names, and descriptive move phrasing while permitting general safety questions and non-leaking opponent piece mentions), deterministic threat-facts template fallback (itself passing `VerifySocraticHint`), single retry, and `RevealHintAnswer()`. Verify with `go test -race` unit and real-Stockfish tests across all 5 real-game test positions.

## 3. Backend Endpoints and Play Tab UI

- [x] 3.1 Add `POST /api/plan/coach` (with per-generation plan caching) and `POST /api/hint` (progressive `level` 1–3 + `reveal_answer: true`, caching `hint_data` per `(generation, fen)`) in the Laravel Go backend. Verify with `go test -race` feature tests.
- [x] 3.2 Update the React + TypeScript Play UI to wire progressive **Nudge**, **Pointer**, and **Answer** controls on plan cards, add the progressive **Hint** button (3 narrowing levels, resetting on move/undo/new game/load) + separate **Show me the answer** button, and render plain fallback indicators whenever `fallback: true`. Verify with frontend TypeScript tests.

## 4. Documentation and Phase 6 Verification

- [x] 4.1 Update project documentation to cover progressive Plan coaching (**Nudge -> Pointer -> Answer**), Socratic **Hint** (3 narrowing levels + **Show me the answer**), and no-LLM template fallback behavior.
- [x] 4.2 Run `go vet ./...`, `go test -race ./...`, `npm run typecheck`, `npm test`, and `npm run build`, verifying all 5 test positions never leak any of the top 3 moves and both Plan coaching and Hints work with no LLM running, before stopping for user review.
