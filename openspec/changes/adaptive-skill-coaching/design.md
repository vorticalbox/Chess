# Design: Adaptive Skill Estimation, Dynamic Difficulty, and Targeted Coaching

## Context

See `proposal.md` for motivation. `src/web_app.py` currently defines 7 static `LEVELS` (`beginner` through `max`), noting that Stockfish 19's `UCI_LimitStrength` + `UCI_Elo` bottoms out around ~1320 Elo (so `beginner` and `casual` use `Skill Level` + `depth` instead). With `sqlite-persistence` (`CoachStore`) storing per-game results, move-grade `loss_cp`, and plan check verdicts, we can compute a grounded, deterministic learner strength estimate and dynamically tune Stockfish to stay right in the learner's "stretch zone".

## Goals / Non-Goals

**Goals:**
- Compute all skill ratings, stretch targets, and blind-spot rankings deterministically in Python from Stockfish + `python-chess` metrics (zero LLM math).
- Deliver a smooth, believable opponent strength curve from ~600 (true post-fundamentals beginner) all the way through 2400+.
- Give the Socratic coach structured, concise awareness of the player's level and top 2–3 habits to push their thinking upward without bloating prompts.

**Non-Goals:**
- Maia neural-net engine integration.
- FIDE/Lichess-calibrated official ratings (this is a local coaching estimate designed for smooth opponent matching and progress tracking).
- Multi-user rating pools.

## Decisions

### 1. Deterministic Skill Estimator (`src/adaptive.py::update_skill_estimate`)
- **Inputs per completed game** (plus optional mid-session signal from checked plans):
  - Game outcome `S in {0.0, 0.5, 1.0}` against opponent `target_elo`.
  - Player's verified Average Centipawn Loss (`acpl`, capped per move at e.g. 500 cp so one mate blunder doesn't blow up the mean) and blunder rate (`blunders / human_moves`).
  - Plan-check hold rate (`plans_held / plans_checked` when plans were used).
- **Update rule (Glicko-inspired damped update + accuracy anchor)**:
  - Compute expected outcome `E = 1 / (1 + 10 ** ((target_elo - estimated_elo) / 400))`.
  - Step size `K` scales with `rating_rd` (fast movement e.g. `K ≈ 64` during initial 3–5 placement games when `rating_rd` is ~300–350; smooth `K ≈ 24` once stabilized around `rating_rd ≈ 80`).
  - Blend outcome update `K * (S - E)` with a gentle accuracy-derived performance anchor (mapping ACPL & blunder rate to an approximate performance band so a player who played a crisp 35-ACPL game against a stronger opponent and narrowly lost still gets credit, while a lucky win after 4 blunders doesn't spike excessively).
  - Clamp `estimated_elo` to `[600, 2400]` and decay `rating_rd` smoothly toward a floor (`65.0`).

### 2. Calibrated 600–2400+ Stockfish Opponent Ladder
- **Stretch target**:
  - Default `stretch_offset = +80` Elo (`+50` to `+120` range), narrowed to `+30` after 2 consecutive losses (and `+0` after 3+ consecutive losses until the player scores a win or draw), clamped to `[600, 2500]`.
- **Sub-1320 calibration (`target_elo < 1320`)**:
  - Stockfish `UCI_Elo` cannot be set below ~1320. Below 1320, map `target_elo` onto a calibrated ladder:
    - `600–750`: `Skill Level 0`, `depth 1`, MultiPV 4 weighted pick among non-mate-in-1 moves (or soft temperature sampling) so a brand-new beginner who just learned the pieces can win material and practice real tactics without being crushed instantly.
    - `750–950`: `Skill Level 1–2`, `depth 2–4`, MultiPV 3 soft pick.
    - `950–1150`: `Skill Level 3–4`, `depth 5–6`.
    - `1150–1319`: `Skill Level 5–6`, `depth 7–8`.
- **1320+ calibration (`target_elo >= 1320`)**:
  - `UCI_LimitStrength = True`, `UCI_Elo = min(target_elo, 2850)`, `time = 0.15..0.35s` (or `Skill Level 20` + `nodes=250000` above 2400).
- All engine plays still run on `self.opp_engine` under `self.opp_lock`, and `self.coach_engine` ALWAYS stays at full strength for grading, Plan checks, and Hints!

### 3. Deterministic Blind-Spot Classifier & Focus Profile
- Classify verified move blunders/mistakes and broken plans using `python-chess` facts already computed by `play_human_move` and `plan_checker`:
  - `hung_piece`: player's move left a piece attacked and undefended (or moved onto an attacked square) and lost material.
  - `check_into_capture`: player gave check onto a square where the checking piece was legally captured for free.
  - `missed_capture`: best move captured a free/higher-value enemy piece (`loss_cp >= 150`) that the player overlooked.
  - `allowed_mate`: move allowed forced checkmate.
  - `hopeful_opponent_move`: plan broke because predicted opponent reply was classified as `"mistake"`.
  - `missed_defense`: opponent's refutation captured a piece the player failed to defend or exploited an immediate threat.
- Rolling window (e.g. last 10 games / 50 graded events in SQLite `coaching_metrics`) produces `focus_summary`:
  - `skill_band` (`"Beginner (~750)"`, `"Developing (~1100)"`, `"Club (~1450)"`, etc.)
  - `target_elo`
  - `top_focus` (up to 3 concise plain-English habits with counts)
  - `strengths` (up to 2 verified positives, e.g. `"plans holding cleanly"`)
- Inject this compact ~60-token JSON summary into the system/user context of `coach_plan()`, `generate_socratic_hint()`, and `chat_about_plan()`, instructing the coach to frame takeaway habits around the learner's current level and blind spots without ever weakening output verification or Socratic withholding.

## Risks / Trade-offs

- **[Sub-1320 Stockfish still playing sharp tactics occasionally]** → Using MultiPV soft selection at the `600–950` beginner rungs prevents Stockfish from randomly playing a 4-move tactical combo against someone who just finished the piece-movement lessons, while still playing legal, instructive chess.
- **[ACPL distortion in already-decided endgame positions]** → Cap per-move `loss_cp` (e.g. 500 cp) and ignore garbage-time moves when the position is already `|eval| > 800 cp` so ACPL accurately reflects real decision-making quality.
- **[Coach over-referencing past blind spots when irrelevant to the current move]** → Instruct the coach to mention a recurring focus habit only when the current verified move/plan actually matches that motif.
