# Design: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## Context

See `proposal.md` for motivation. This is Phase 10 of the greenfield chess teaching system. Phase 1 (`src/engine.py`) already exposes `OpponentEngine.play_move(board, config)` supporting both preset `LEVELS` and custom Elo/Skill/depth/MultiPV soft-selection configs, Phase 3 (`src/storage.py`) persists `learner_profile` and `coaching_metrics`, Phase 4 (`src/web_app.py`) supports clean game completions including **Resign** and **Offer/Claim Draw**, and Phase 9 (`src/lessons.py`) can seed an initial `estimated_elo` band when an experienced player skips Fundamentals.

## Goals / Non-Goals

**Goals:**
- Compute all skill ratings, stretch targets, and blind-spot rankings deterministically in Python from Stockfish + `python-chess` metrics (zero LLM math).
- Deliver a smooth, believable opponent strength curve from ~600 (true post-fundamentals beginner) through 2400+ executed cleanly inside `OpponentEngine` (never leaking raw UCI plumbing into `web_app.py`).
- Update ratings only on completed games (checkmate, stalemate, draw, or resign) so abandoned/paused games never distort the estimate.
- Give the Socratic coach structured, concise awareness of the player's level and top 2–3 recurring habits without bloating prompts or relaxing non-leakage verification.

**Non-Goals:**
- Maia neural-net engine integration.
- Official FIDE/Lichess rating calibration (this is a local coaching estimate for smooth opponent matching and progress tracking).
- Multi-user rating pools.

## Decisions

### 1. Deterministic Skill Estimator (`src/adaptive.py::update_skill_estimate`)
- **Trigger**: Runs when a game transitions to `status == "completed"` (`checkmate`, `stalemate`, `resign`, `draw_agreement`, `insufficient_material`, `threefold`, `fifty_move`). Games left `active` (paused/resumable) or deleted/abandoned do NOT trigger win/loss Elo updates (though their per-move and per-plan `coaching_metrics` still feed the rolling Focus Profile).
- **Inputs per completed game**:
  - Outcome `S in {0.0, 0.5, 1.0}` against opponent `target_elo`.
  - Player's verified Average Centipawn Loss (`acpl`, capped per move at 500 cp and excluding garbage-time moves where `|eval| > 800 cp`) and blunder rate (`blunders / human_moves`).
  - Plan-check hold rate (`plans_held / plans_checked` when plans were used).
- **Update rule (Glicko-inspired damped update + accuracy anchor)**:
  - Expected outcome `E = 1 / (1 + 10 ** ((target_elo - estimated_elo) / 400))`.
  - Step size `K` scales with `rating_rd` (fast movement e.g. `K ≈ 64` during initial 3–5 placement games when `rating_rd` is ~300–350, including after an onboarding skill-band self-select; smooth `K ≈ 24` once stabilized near `rating_rd ≈ 65–80`).
  - Blend outcome update `K * (S - E)` with a gentle accuracy-derived performance anchor so a crisp 35-ACPL loss against a stronger opponent still earns credit while a lucky win after multiple blunders doesn't spike erratically.
  - Clamp `estimated_elo` to `[600, 2400]` and decay `rating_rd` smoothly toward `65.0`.

### 2. Calibrated 600–2400+ `OpponentEngine` Ladder (`build_opponent_config`)
- **Stretch target**:
  - Default `stretch_offset = +80` Elo (`+50` to `+120` range), narrowed to `+30` after 2 consecutive decisive losses and `+0` after 3+ consecutive losses until the player scores a win or draw, clamped to `[600, 2500]`.
- **Sub-1320 calibration (`target_elo < 1320`)**:
  - Returns a structured config dict passed straight to `OpponentEngine.play_move(board, config)`:
    - `600–750`: `Skill Level 0`, `depth 1`, `multipv: 4`, `soft_pick: True` (weighted pick among reasonable non-mate-in-1 candidates so brand-new beginners can practice real tactics without being crushed instantly).
    - `750–950`: `Skill Level 1–2`, `depth 2–4`, `multipv: 3`, `soft_pick: True`.
    - `950–1150`: `Skill Level 3–4`, `depth 5–6`.
    - `1150–1319`: `Skill Level 5–6`, `depth 7–8`.
- **1320+ calibration (`target_elo >= 1320`)**:
  - `UCI_LimitStrength: True`, `UCI_Elo: min(target_elo, 2850)`, `time: 0.15..0.35` (or full-strength `Skill Level 20` + `nodes=250000` above 2400).
- `AnalysisEngine` ALWAYS remains at full strength for grading, Plan checks, Hints, and Chat!

### 3. Deterministic Blind-Spot Classifier & Focus Profile
- Classify verified move blunders/mistakes and broken plans using `python-chess` facts already computed by `play_human_move` and `plan_checker`:
  - `hung_piece`, `check_into_capture`, `missed_capture`, `allowed_mate`, `hopeful_opponent_move`, `missed_defense`.
- Rolling window (last 10 games / 50 graded events in SQLite `coaching_metrics`) produces `focus_summary`:
  - `skill_band` (`"Beginner (~750)"`, `"Developing (~1100)"`, `"Club (~1450)"`, etc.)
  - `target_elo`
  - `top_focus` (up to 3 concise plain-English habits with counts)
  - `strengths` (up to 2 verified positives, e.g. `"plans holding cleanly"`)
- Inject this compact ~60-token summary into `coach_plan()`, `generate_socratic_hint()`, and `chat_about_plan()` prompts, instructing the coach to mention a recurring habit only when it applies to the current verified position and without ever weakening output verification or strict Socratic non-leakage.

## Risks / Trade-offs

- **[Sub-1320 Stockfish playing sudden sharp tactics]** → MultiPV soft selection inside `StockfishOpponentEngine.play_move()` at the `600–950` rungs keeps beginner games instructive while remaining 100% legal and testable with `FakeOpponentEngine`.
- **[ACPL distortion in decided endgames]** → Capping per-move `loss_cp` at 500 cp and excluding `|eval| > 800 cp` garbage-time moves keeps ACPL honest.
- **[Coach over-referencing past blind spots]** → Prompt guidance restricts mentioning a focus habit to positions where the current verified move/plan exhibits that motif.
