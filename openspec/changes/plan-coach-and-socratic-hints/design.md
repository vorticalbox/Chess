# Design: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## Context

This is Phase 6 of the greenfield Go + Laravel Go chess teaching system. Phase 5's plan checker produces a structured `PlanCheckResult` containing per-ply evaluations, punishing-piece facts, opponent classifications, break point, and template verdicts, while Phase 1's engine abstraction provides concurrency-safe `AnalysisEngine.TopMoves()` and check-safe `AnalysisEngine.NullMoveThreat()`, and Phase 2's `CoachLLM` adapter over `go.laravel.com/ai` provides multi-provider `Chat()` and `LogFallback()`.

## Goals / Non-Goals

**Goals:**
- Enforce Nudge/Pointer non-leakage structurally (omitting `best_move` from the prompt) AND defensively (in `VerifyPlanOutput`).
- Keep all threat extraction (`last_move` attacks/opened lines, hanging player pieces, null-move threat search via `AnalysisEngine.NullMoveThreat()`) 100% deterministic in Go (`corentings/chess/v3` + Stockfish).
- Enforce a strict zero-leakage Hint verifier: forbid ALL top-3 MultiPV moves in SAN/UCI, ANY top-3 destination square anywhere in the text (even for enemy-occupied squares like `e5` when `Qxe5` is a top-3 candidate), specific player piece types matching a top-3 move, and descriptive move phrasing — while cleanly allowing general safety questions (`"Is anything of yours undefended?"`) and square-less / non-destination opponent piece references (`"Think about what their queen and bishop are both pointing at."`).

**Non-Goals:**
- Free-form multi-turn chat or saving plan branches (Phase 7).
- SVG arrow/highlight overlay rendering (added in Phase 8, though Socratic hints return non-leaking threat-square facts ready for Phase 8's overlay).

## Decisions

### 1. Clean Go service separation: Plan Coaching and Socratic Hints
- **Plan Coaching service**:
  - `BuildPlanCoachPrompt(planResult, level, focusProfile)` where `level` is `"nudge"`, `"pointer"`, or `"answer"`.
  - `VerifyPlanOutput(planResult, level, text) []string` (empty slice means pass).
  - `RenderPlanStepTemplate(planResult, level) string`.
  - `CoachPlan(ctx, llm, planResult, level, opts)` with 1 retry + `LogFallback()` + labeled fallback.
- **Socratic Hint service**:
  - `ExtractThreatFacts(ctx, analysisEngine, pos, moveHistory)` (last-move attacks/opened lines from move history, undefended attacked player pieces, and `analysisEngine.NullMoveThreat(ctx, pos, 25000)` which safely returns `nil` when in check).
  - `ComputeSocraticHintData(ctx, analysisEngine, pos, moveHistory, nodes)` (MultiPV-3 via `analysisEngine.TopMoves(ctx, pos, 3, 35000)` + `ExtractThreatFacts`). Hint levels:
    - Level 1: if `in_real_danger`, ask about the immediate threat; otherwise ask about the most important shared idea or the problem the only good move solves. Keep the question general.
    - Level 2: narrow to the threatened area or shared idea (undefended piece, open line, king safety) without naming a top-3 destination square or candidate player piece.
    - Level 3: the narrowest remaining non-leaking cue (which wing, whether something is undefended, whether the king is safe). Still never reveal the answer.
  - Hints always analyze the live game FEN. **Hint** is disabled while Plan Mode is active.
  - `VerifySocraticHint(hintData, pos, text) []string`.
  - `RenderHintTemplate(hintData, level) string` (guaranteed to pass `VerifySocraticHint`!).
  - `GenerateSocraticHint(ctx, analysisEngine, llm, pos, moveHistory, opts)` with 1 retry + `LogFallback()` + labeled fallback.
  - `RevealHintAnswer(hintData, pos)` formatting the verified best move and concise explanation only when explicitly requested.

### 2. Structural prompt gating for Nudge / Pointer / Answer
- **Nudge**: Passes `break_ply`, the player's planned move that runs into trouble (e.g. `Ng4+`, `"your knight on g4"`), and high-level consequence type (`"can be captured"`, `"allows check"`, `"opponent has a stronger reply"`). Omits punishing piece/square AND omits the better move.
- **Pointer**: Adds `punishing_facts` (e.g. `"their pawn on h3"`, `was_last_to_move: true`) or the opponent's missed threat piece/square. Still strictly omits the better move (`best_san`, `best_uci`, `best_pv`).
- **Answer**: Full verified facts including user `note` (or explicit `note: null` with instruction `"The user did not leave a note; do NOT invent or guess their motive"`), what goes wrong, what was missed, `best_move` (with piece/square and short line), and sound early moves deserving specific credit.

### 3. Strict MultiPV-3 Hint Verifier (Zero-Leakage)
- Collect across all `m` in top-3 MultiPV moves:
  - `sanSet`: SAN with and without `+`/`#`, plus UCI string.
  - `destSquares`: `{m.S2().String()}`.
  - `movedPieces`: piece names at `m.S1()` (player's piece types among the 3 candidates).
- Verifier checks:
  1. Length & sentence count: non-empty, 1–2 concise sentences.
  2. **No SAN or UCI of any top-3 move** (word-boundary regex, case-sensitive for piece SAN, case-insensitive for UCI).
  3. **Strict ban on ALL top-3 destination squares**: reject any `\b[a-h][1-8]\b` intersecting `dest_squares` anywhere in the text — even for squares occupied by an opponent piece (e.g. when `Qxe5` is a top-3 candidate, `e5` is banned everywhere, prompting square-less questions like `"Is any of their pieces sitting undefended?"`).
  4. **No naming of a candidate player piece to move**: reject phrases naming a specific player piece type in `moved_pieces` (`your <piece>`, `the <piece>` not attributed to the opponent via `their`/`opponent's`/enemy-color), plus action verbs (`move your`, `play your`, `develop your`, `castle`, `push your pawn`, `put/bring/retreat/slide/place your <piece>`). General non-piece safety questions (`"Is anything of yours undefended?"`, `"Are all of your pieces protected?"`, `"What are all the ways you could take back?"`) are explicitly allowed.
  5. **Descriptive phrasing check**: reject spatial/relative placement patterns (`in front of your king`, `next to your king`, `behind your pawn`, `to the corner`, `to safety` coupled with a candidate piece, or `take back with your <piece>`).
  6. **Opponent piece mentions without destination-square leaks**: allow `"their queen"`, `"their bishop"`, `"their knight"`, `"their rook"`, `"their pawn"` (and enemy side name) so examples like `"Think about what their queen and bishop are both pointing at."` pass cleanly.
- Retry once with concrete error feedback; if retry fails, emit deterministic threat-facts template (verified by `VerifySocraticHint`) with `fallback: true` and `fallback_reason`.
- Templates MUST obey the same destination-square ban. If a threat square is also a top-3 destination, the template uses square-less phrasing such as `"Is any of their pieces sitting undefended?"`.
- Session `allow_answer` starts `false`. It becomes `true` only after plan **Answer**, hint **Show me the answer**, or an explicit chat/review reveal, and resets on every live position or branch change.

### 4. HTTP API & Play Tab UI wiring
- `POST /api/plan/coach`: takes `{ generation, plan_id, level: "nudge"|"pointer"|"answer", model }` (caching the latest checked plan on `session` keyed by `generation` + `plan_id` so stepping Nudge -> Pointer -> Answer does not re-run Stockfish).
- `POST /api/hint`: takes `{ generation, model, level: 1|2|3, reveal_answer: false }` (caching `hint_data` per `(generation, fen)` so clicking Hint 2nd/3rd time or **Show me the answer** is instant and consistent).
- UI controls:
  - Plan verdict card gets progressive buttons: **Nudge**, **Pointer**, **Answer**, plus existing **Show me** replay and expandable move-by-move details.
  - Play footer has **Hint** (tracks `hintLevel` 1..3 for current FEN, resets on move/undo/new game/load) and renders a separate **Show me the answer** button inside the hint card.
  - Persist plan-coach and hint cards to `chat_messages` so auto-resume restores them.

## Risks / Trade-offs

- **[Strict destination-square ban increasing fallback rate on hanging-enemy-piece positions]** → Explicit prompt instructions telling the model *"Never mention ANY square name from the candidate moves, even if an enemy piece sits there — ask a square-less question like 'Is one of their pieces undefended?'"* plus 1 targeted retry keeps valid LLM hints high while guaranteeing 0% destination-square leakage.
- **[Null-move search on zugzwang or already-winning positions]** → Only set `in_real_danger = true` when `NullMoveThreat` finds a concrete forcing threat (mate, capture of undefended/valuable material, or eval swing >= 150 cp).
