# Design: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## Context

See `proposal.md` for motivation. This is Phase 6 of the greenfield chess teaching system. Phase 5 (`src/plan_checker.py`) produces a structured `plan_result` dict containing per-ply evaluations, punishing-piece facts, opponent classifications, break point, and template verdicts, while Phase 1 (`src/engine.py`) provides thread-safe `AnalysisEngine.top_moves()` and check-safe `AnalysisEngine.null_move_threat()`, and Phase 2 (`src/llm.py`) provides multi-provider `chat()` and `log_fallback()`.

## Goals / Non-Goals

**Goals:**
- Enforce Nudge/Pointer non-leakage structurally (omitting `best_move` from the prompt) AND defensively (in `verify_plan_output`).
- Keep all threat extraction (`last_move` attacks/opened lines, hanging player pieces, null-move threat search via `AnalysisEngine.null_move_threat()`) 100% deterministic in `python-chess` + Stockfish.
- Enforce a strict zero-leakage Hint verifier: forbid ALL top-3 MultiPV moves in SAN/UCI, ANY top-3 destination square anywhere in the text (even for enemy-occupied squares like `e5` when `Qxe5` is a top-3 candidate), specific player piece types matching a top-3 move, and descriptive move phrasing — while cleanly allowing general safety questions (`"Is anything of yours undefended?"`) and square-less / non-destination opponent piece references (`"Think about what their queen and bishop are both pointing at."`).

**Non-Goals:**
- Free-form multi-turn chat or saving plan branches (Phase 7).
- SVG arrow/highlight overlay rendering (added in Phase 8, though `socratic_hint` returns non-leaking threat-square facts ready for Phase 8's overlay).

## Decisions

### 1. Clean module split: `src/plan_coach.py` and `src/socratic_hint.py`
- **`src/plan_coach.py`**:
  - `build_plan_coach_prompt(plan_result, level, focus_profile=None)` where `level in ("nudge", "pointer", "answer")`.
  - `verify_plan_output(plan_result, level, text) -> list[str]` (empty list means pass).
  - `render_plan_step_template(plan_result, level) -> str`.
  - `coach_plan(plan_result, level, model=None, call_model=True, llm_chat=None, focus_profile=None) -> dict` with 1 retry + `log_fallback()` + labeled fallback.
- **`src/socratic_hint.py`**:
  - `extract_threat_facts(analysis_engine, board) -> dict` (last-move attacks/opened lines via `board.move_stack`, undefended attacked player pieces, and `analysis_engine.null_move_threat(board, nodes=25000)` which safely returns `None` when `board.is_check()`).
  - `compute_socratic_hint_data(analysis_engine, board, nodes=35000) -> dict` (MultiPV-3 via `analysis_engine.top_moves(board, k=3, nodes=nodes)` + `extract_threat_facts`).
  - `verify_socratic_hint(hint_data, board, text) -> list[str]`.
  - `render_hint_template(hint_data, level) -> str` (guaranteed to pass `verify_socratic_hint`!).
  - `generate_socratic_hint(analysis_engine, board, model=None, level=1, call_model=True, llm_chat=None, focus_profile=None, hint_data=None) -> dict` with 1 retry + `log_fallback()` + labeled fallback.
  - `reveal_hint_answer(hint_data, board) -> dict` formatting the verified best move and concise explanation only when explicitly requested.

### 2. Structural prompt gating for Nudge / Pointer / Answer
- **Nudge**: Passes `break_ply`, the player's planned move that runs into trouble (e.g. `Ng4+`, `"your knight on g4"`), and high-level consequence type (`"can be captured"`, `"allows check"`, `"opponent has a stronger reply"`). Omits punishing piece/square AND omits the better move.
- **Pointer**: Adds `punishing_facts` (e.g. `"their pawn on h3"`, `was_last_to_move: true`) or the opponent's missed threat piece/square. Still strictly omits the better move (`best_san`, `best_uci`, `best_pv`).
- **Answer**: Full verified facts including user `note` (or explicit `note: null` with instruction `"The user did not leave a note; do NOT invent or guess their motive"`), what goes wrong, what was missed, `best_move` (with piece/square and short line), and sound early moves deserving specific credit.

### 3. Strict MultiPV-3 Hint Verifier (Zero-Leakage)
- Collect across all `m` in top-3 MultiPV moves:
  - `san_set`: SAN with and without `+`/`#`, plus UCI string.
  - `dest_squares`: `{chess.square_name(m.to_square)}`.
  - `moved_pieces`: `{chess.piece_name(board.piece_type_at(m.from_square))}` (player's piece types among the 3 candidates).
- Verifier checks:
  1. Length & sentence count: non-empty, 1–2 concise sentences.
  2. **No SAN or UCI of any top-3 move** (word-boundary regex, case-sensitive for piece SAN, case-insensitive for UCI).
  3. **Strict ban on ALL top-3 destination squares**: reject any `\b[a-h][1-8]\b` intersecting `dest_squares` anywhere in the text — even for squares occupied by an opponent piece (e.g. when `Qxe5` is a top-3 candidate, `e5` is banned everywhere, prompting square-less questions like `"Is any of their pieces sitting undefended?"`).
  4. **No naming of a candidate player piece to move**: reject phrases naming a specific player piece type in `moved_pieces` (`your <piece>`, `the <piece>` not attributed to the opponent via `their`/`opponent's`/enemy-color), plus action verbs (`move your`, `play your`, `develop your`, `castle`, `push your pawn`, `put/bring/retreat/slide/place your <piece>`). General non-piece safety questions (`"Is anything of yours undefended?"`, `"Are all of your pieces protected?"`, `"What are all the ways you could take back?"`) are explicitly allowed.
  5. **Descriptive phrasing check**: reject spatial/relative placement patterns (`in front of your king`, `next to your king`, `behind your pawn`, `to the corner`, `to safety` coupled with a candidate piece, or `take back with your <piece>`).
  6. **Opponent piece mentions without destination-square leaks**: allow `"their queen"`, `"their bishop"`, `"their knight"`, `"their rook"`, `"their pawn"` (and enemy side name) so examples like `"Think about what their queen and bishop are both pointing at."` pass cleanly.
- Retry once with concrete error feedback; if retry fails, emit deterministic threat-facts template (verified by `verify_socratic_hint`) with `fallback: True` and `fallback_reason`.

### 4. HTTP API & Play Tab UI wiring
- `POST /api/plan/coach`: takes `{ generation, plan_id, level: "nudge"|"pointer"|"answer", model }` (caching the latest checked plan on `session` keyed by `generation` + `plan_id` so stepping Nudge -> Pointer -> Answer does not re-run Stockfish).
- `POST /api/hint`: takes `{ generation, model, level: 1|2|3, reveal_answer: false }` (caching `hint_data` per `(generation, fen)` so clicking Hint 2nd/3rd time or **Show me the answer** is instant and consistent).
- UI controls:
  - Plan verdict card gets progressive buttons: **Nudge**, **Pointer**, **Answer**, plus existing **Show me** replay and expandable move-by-move details.
  - Play footer has **Hint** (tracks `hintLevel` 1..3 for current FEN, resets on move/undo/new game/load) and renders a separate **Show me the answer** button inside the hint card.

## Risks / Trade-offs

- **[Strict destination-square ban increasing fallback rate on hanging-enemy-piece positions]** → Explicit prompt instructions telling the model *"Never mention ANY square name from the candidate moves, even if an enemy piece sits there — ask a square-less question like 'Is one of their pieces undefended?'"* plus 1 targeted retry keeps valid LLM hints high while guaranteeing 0% destination-square leakage.
- **[Null-move search on zugzwang or already-winning positions]** → Only set `in_real_danger = True` when `null_move_threat` finds a concrete forcing threat (mate, capture of undefended/valuable material, or eval swing >= 150 cp).
