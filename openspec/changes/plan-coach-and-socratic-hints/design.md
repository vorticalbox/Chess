# Design: Conversational Plan Coaching, Socratic Hints, and Strict Output Verification

## Context

See `proposal.md` for motivation. Phase 2 (`plan-mode-engine`) produces a rich deterministic `plan_result` dict containing per-ply evaluations, punishing-piece facts, opponent classifications, break point, and template verdicts. Meanwhile, `src/strategic_live.py::verify_strategic_output()` is tightly coupled to the 5 single-move strategic modes (`commentator`, `coach`, `teacher`, `analyst`, `hint` single-move payload) and does not know about multi-ply plan boards, Nudge/Pointer/Answer gating, MultiPV-3 candidate sets, or opponent-vs-player piece distinctions.

## Goals / Non-Goals

**Goals:**
- Enforce Nudge/Pointer non-leakage structurally (by omitting `best_move` from the prompt) AND defensively (in the verifier).
- Keep all threat extraction (`last_move` attacks/opened lines, hanging player pieces, null-move threat search) 100% deterministic in `python-chess` + Stockfish.
- Make the Hint leak verifier strict enough to catch SAN/UCI, destination squares, player piece names, and descriptive move phrases across all 3 MultiPV moves without rejecting valid opponent-piece mentions.
- Preserve existing `src/strategic_live.py` single-move modes (PGN Review, FEN Analyzer, Play move commentary) untouched.

**Non-Goals:**
- Modifying `verify_strategic_output()` for existing PGN/FEN modes.
- Free-form multi-turn chat or saving plan branches (Phase 4).
- Fine-tuning a model on plan-coaching data.

## Decisions

### 1. Dedicated module(s) for Plan Coaching and Socratic Hints
- **Decision**: Add `src/plan_coach.py` (or split `src/plan_coach.py` + `src/socratic_hint.py`) containing:
  - `build_plan_coach_prompt(plan_result, level)` where `level in ("nudge", "pointer", "answer")`.
  - `verify_plan_output(plan_result, level, text)`
  - `render_plan_step_template(plan_result, level)` (reusing Phase 2 templates for `answer` and concise slices for `nudge` and `pointer`)
  - `coach_plan(plan_result, level, model, call_model=True)` with 1 retry + labeled fallback + logging.
  - `extract_threat_facts(engine, board)` (last-move attacks/opened lines using `board.move_stack`, undefended attacked player pieces, and null-move Stockfish search skipped when `board.is_check()`).
  - `compute_socratic_hint_data(engine, board)` (MultiPV 3 + `extract_threat_facts`).
  - `verify_socratic_hint(hint_data, board, text)`
  - `render_hint_template(hint_data, level)`
  - `generate_socratic_hint(engine, board, model, level=1, call_model=True)` with 1 retry + labeled fallback + logging.
- **Alternative considered**: Extending `src/strategic_live.py` with more branches inside `build_live_payload` and `verify_strategic_output`. Rejected because the prompt explicitly notes `verify_strategic_output()` is written for single-move modes and keeping plan/hint logic modular avoids regressions in the 55 existing tests.

### 2. Structural prompt gating for Nudge / Pointer / Answer
- **Nudge prompt payload**: Only passes `break_ply`, the player's planned move that runs into trouble (e.g., `Ng4+`, `"your knight on g4"`), and high-level consequence type (`"can be captured"`, `"allows check"`, `"opponent has a stronger reply"`). Omits punishing piece/square AND omits the better move.
- **Pointer prompt payload**: Adds `punishing_facts` (e.g., `"their pawn on h3"`, `was_last_to_move: true`) or the opponent's missed threat piece/square. Still strictly omits the better move (`best_san`, `best_uci`, `best_pv`).
- **Answer prompt payload**: Full verified facts including user `note` (or explicit `note: null` with instruction `"The user did not leave a note; do NOT invent or guess their motive"`), what goes wrong, what was missed, `best_move` (with piece/square and short line), and sound early moves deserving specific credit.

### 3. Null-move threat search safety
- **Decision**: In `extract_threat_facts(engine, board)`:
  - If `board.is_check()`, set `null_move_threat = None` and `in_check = True`.
  - Otherwise, copy the board (`null_b = board.copy(stack=False)`), set `null_b.turn = not board.turn`, `null_b.ep_square = None`, check `null_b.is_valid()`, and run `search(engine, null_b, nodes=25000, k=1, move=None)` under `engine_lock`.
  - Extract the threat move, whether it is checkmate/check/capture, the target piece/square, and the eval swing so the system can determine `in_real_danger: bool` (e.g., opponent threat mates, captures undefended/higher material, or swings eval >= 150 cp).

### 4. Strict MultiPV-3 Hint Verifier
- Collect for all `m` in top-3 MultiPV moves:
  - `san_set`: SAN with and without `+`/`#`, UCI string.
  - `dest_squares`: `{chess.square_name(m.to_square)}`.
  - `moved_pieces`: `{chess.piece_name(board.piece_type_at(m.from_square))}` (player's piece types among the 3 candidates).
- Verifier checks:
  1. Length & sentence count: non-empty, <= 2 sentences (concise 1–2 sentences).
  2. **No SAN or UCI of any top-3 move** (word-boundary regex, case-sensitive for piece SAN and case-insensitive for UCI).
  3. **No destination square of any top-3 move** anywhere in the text (`\b[a-h][1-8]\b` intersecting `dest_squares`, unless explicitly a square occupied by an opponent piece being named—Wait: prompt says *"No move, no destination square, and don't name the piece to move. Naming the opponent's piece is fine."* So forbidding ANY destination square of the top 3 moves strictly enforces "no destination square"!).
  4. **No naming of the player's piece to move**: reject phrases referencing the player's own piece (`your <piece>`, `the <piece>` when not prefixed by opponent attribution like `their`/`opponent's`/`White's`/`Black's` for the opponent side) for any piece type in `moved_pieces`, plus action verbs (`move your`, `play your`, `develop your`, `castle`, `push your pawn`, `put your <piece>`, `bring your <piece>`, `retreat your <piece>`, `slide your <piece>`, `place your <piece>`).
  5. **Descriptive phrasing check**: reject spatial/relative placement patterns like `in front of your king`, `next to your king`, `behind your pawn`, `to the corner`, `to safety` coupled with a candidate piece/king, or explicit recapture piece instructions (`take back with your <piece>`).
  6. **Opponent piece allowance**: explicitly allow `"their queen"`, `"their bishop"`, `"their pawn"`, `"their knight"`, `"their rook"` (and opponent side name) so valid examples like `"Think about what their queen and bishop are both pointing at."` pass cleanly.
- Retry once with concrete error feedback; if retry fails, emit deterministic threat-facts template (which itself is verified by `verify_socratic_hint`!) with `fallback: true`.

### 5. HTTP API & Play Tab UI wiring
- `POST /api/plan/coach`: takes `{ generation, plan_id_or_result, moves, note, level: "nudge"|"pointer"|"answer", model }` (caching the latest checked plan on `session` keyed by `generation` + `plan_id` so clicking Nudge -> Pointer -> Answer does not re-run Stockfish!).
- `POST /api/hint`: on the Play tab, defaults to the reworked Socratic hint flow taking `{ generation, model, level: 1|2|3, reveal_answer: false }` (and caches MultiPV-3 + threat facts per `(generation, fen)` so clicking Hint 2nd/3rd time or **Show me the answer** is fast and consistent). Existing FEN Analyzer / other callers of `coach_strategic("hint", ...)` continue to work without breaking existing tests.
- UI controls:
  - Plan verdict card gets progressive buttons: **Nudge** (default initial coaching step or clickable), **Pointer**, **Answer**, plus existing **Show me** replay and expandable move-by-move details.
  - Play footer keeps **💡 Coach Hint** (tracks `hintLevel` 1..3 for current FEN, label updates e.g. `💡 Narrower Hint (2/3)`), and renders a **Show me the answer** button inside the hint card.

## Risks / Trade-offs

- **[Over-strict hint verifier causing frequent fallbacks]** → Mitigate by carefully allowing opponent-piece nouns (`their queen`, `their bishop`, `White's rook` when human is Black) and general non-piece questions (`"is anything of yours undefended?"`, `"what are all the ways you could take back?"`), and testing against both synthetic good/bad examples from the spec and live model outputs across the 5 test positions.
- **[Null-move search on zugzwang or already-winning positions]** → Only flag `in_real_danger` when the null-move search reveals a concrete forcing threat (checkmate, capture of undefended/valuable piece, or significant eval drop relative to current eval), avoiding false alarm hints in quiet positions.
- **[Token cap on full plan Answer with thinking models]** → Plan `answer` explanations need to stay concise (4 short sentences) while still giving thinking/reasoning models room if enabled; honor `LLM_MAX_TOKENS` (from Phase 1) and retain truncation logging.
