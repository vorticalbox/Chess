# UI/UX Layout, Visual Design, and Move-Strip Fork Specification

Canonical UI/UX specification shared across Phases 4–11 (`core-play-app`, `plan-mode-engine`, `plan-coach-and-socratic-hints`, `plan-conversation-and-branches`, `game-forking-and-coach-ui-tools`, `chess-fundamentals-onboarding`, `adaptive-skill-coaching`, and `post-game-key-moments-review`).

## 1. Workspace Layout (Laptop-First 2-Column Split + Top Move Strip)

Designed to keep the SVG chess board large and uncramped on 13–14" laptop screens even when Plan Mode, Socratic Hints, Coach Chat, Saved Plans, and Playable Forks are all active:

```text
+-------------------------------------------------------------------------+
| Header: [Play | Learn]   [Difficulty / Adaptive]  [Model]  [Games] [⚙]  |
+-------------------------------------------------------------------------+
| Top Move Strip:  1. e4 e5  2. Nf3 Nc6  3. Bc4• Bc5  4. c3⑂ Nf6  ...     |
|                  (clicking any move previews it + opens Move/Fork menu) |
+------------------------------------+------------------------------------+
| [Eval?]  Opponent captured (+N)    | Coach & Chat Rail                  |
|          +----------------------+  |  - Move grade & commentary cards   |
|          |                      |  |  - Plan verdict + Nudge/Ptr/Answer |
|          |   SVG <ChessBoard>   |  |  - Socratic Hint card              |
|          |  (Walnut / Cream)    |  |  - Position-change dividers        |
|          |                      |  |  - Persistent Coach Chat history   |
|          +----------------------+  |  - Plain fallback badges           |
|          Player captured (+N)      | ---------------------------------- |
|  [Plan] [Hint] [Undo] [Flip]       | [ Ask the coach about this... ] [>] |
|  [Resign] [Draw] [New] [PGN]       |                                    |
+------------------------------------+------------------------------------+
```

- **Top App Bar**: Compact single row with `Play` | `Learn` navigation tabs, Difficulty / Adaptive target pill (opens Progress & Focus drawer in Phase 10), LLM Model selector (honoring `LLM_MODEL`, posting changes to `POST /api/model`), Saved Games drawer trigger, Eval Bar toggle (OFF by default), and Audio Mute toggle.
  - **Phase 4 chrome subset**: Phase 4 renders Play, the difficulty selector (manual presets only), Model, Games, Eval, Audio, the settings gear, New Game color + level controls, Undo, Flip, Resign, Draw, and Copy/Download PGN. `Learn` is visible and disabled until Phase 9. **Plan** appears in Phase 5, **Hint** in Phase 6, the chat composer in Phase 7, Fork popover actions in Phase 8, Adaptive in Phase 10, and **Review Key Moments** in Phase 11. Later-phase controls stay absent or disabled until their phase lands.
  - **New Game**: Opens a compact color picker (`White` / `Black`, default `White`) plus the current difficulty. Confirming starts `POST /api/new_game`.
  - **Settings gear**: Opens a read-only local status popover showing Stockfish path/found state, SQLite path, `LLM_API`, and the active model. Model changes stay on the header Model selector.
- **Horizontal Past Moves Strip (Across the Top)**:
  - Horizontally scrollable single-row filmstrip spanning above the 2-column workspace (`1. e4 e5 · 2. Nf3 Nc6 · ...`), auto-scrolling smoothly to keep the active/latest ply in view.
  - Plies with **Saved Plans** (Phase 7) show a subtle amber dot badge; plies with **Playable Forks** (Phase 8) show a compact indigo branch icon + count (`⑂ 2`); Phase 11 key-moment plies show a distinct rose/amber ring.
- **Left Column — Board Zone**:
  - Optional slim vertical **Eval Bar** alongside the left edge of the board (hidden by default; toggleable in the header).
  - **Captured pieces & material delta (`+3`)** strips directly above (opponent) and below (player) the board, flipping cleanly when board orientation flips.
  - Large responsive square SVG `<ChessBoard>` (`min(70vh, 620px)` on desktop/laptop) with crisp inner square coordinates (`a–h`, `1–8`), piece-glide animation, non-destructive `previewState`, and SVG highlight/arrow overlay layer.
  - Clean action bar beneath the board: primary teaching actions (**Plan**, **Hint**) + game controls (**Undo**, **Flip**, **Resign**, **Draw**, **New Game**, **Copy/Download PGN**).
- **Right Column — Coach & Chat Rail**:
  - Dedicated scrollable coaching stream showing single-move coaching cards, Plan Mode note/verdict/progressive **Nudge → Pointer → Answer** + **Show me** controls, Socratic Hint progression + **Show me the answer**, position/branch dividers, and multi-turn Coach Chat messages (`ui_actions` replay/fork buttons).
  - Sticky chat composer pinned at the bottom of the right column (Phase 7+) so conversation stays visible right beside the board without squeezing board size.
  - Below `lg` narrow viewports, stacks cleanly into Board Zone above Coach Rail while keeping the Top Move Strip above the board.

## 2. Move Inspection & Fork UI Design (Top Move Strip Interaction)

Clicking any past move in the horizontal Top Move Strip powers historical review, Saved Plan reopening (Phase 7), and Playable Move-Tree Forking (Phase 8) from one unified interaction:

### A. Clicking Any Move in the Top Strip
1. **Non-destructive position preview**: Immediately renders that ply's historical board position on `<ChessBoard previewState>` (displaying a compact `"Viewing move 6 — Back to live"` pill above the board; never mutating the live game).
2. **Anchored Move & Fork Popover**: Opens a compact popover directly beneath the clicked move pill containing:
   - **Fork from here** (Phase 8): optional short label input (placeholder e.g. `"Try Na5"`) + primary **Fork from here** button calling `POST /api/branch/fork` to create and enter a playable sandbox branch rooted at that ply.
   - **Existing Forks at this ply** (Phase 8): if one or more forks already branch off this ply, lists each fork as a clickable pill (showing its label and ply count, plus a delete `×` control) so the player can jump straight into any competing branch.
   - **Saved Plans at this ply** (Phase 7): if checked plans are anchored at this ply, lists each plan with its concise `Holds` / `Breaks at ply X` badge and player note so clicking reopens its verdict and **Show me** replay on the preview board.
   - **Back to live** action (also triggered by pressing `Esc` or clicking outside).

### B. Inside a Playable Sandbox Fork (Forked Move Strip Breadcrumb)
When a non-mainline fork is active, the horizontal Top Move Strip transforms cleanly into a single-row breadcrumb without needing a separate tree sidebar:

```text
Mainline prefix (muted): 1. e4 e5 ... 6. Bc4  ▸  [⑂ Fork: "Try Na5" ▾]  [Return to Mainline]  ▸  6... Na5  7. Bb3 ...
```

- **Shared prefix (`1..fork_ply`)**: Rendered muted to show where the fork branched from. Clicking any prefix move still lets you inspect or create a competing fork from that earlier ply.
- **Fork Breadcrumb Chip**: Shows the active fork's label, a quick dropdown/switcher if multiple forks exist on this game (with per-fork delete `×`), and a prominent one-click **Return to Mainline** button (`POST /api/branch/switch` -> `"main"`).
- **Post-fork moves**: Rendered crisply after the breadcrumb chip; **Undo** stops cleanly at the fork chip boundary so mainline moves are never undone from inside a fork.
- **Distinct visual framing**:
  - **Playable Sandbox Fork**: Indigo/violet border + `"SANDBOX FORK — NOT MAIN GAME"` banner above the board.
  - **Plan Mode**: Amber dashed border + `"PLANNING — NOT REAL GAME"` banner above the board (can be used inside either Mainline or a Sandbox Fork without visual ambiguity).
- **Coach-offered `open_fork` (Phase 8)**: Clicking **"Try this fork: \<label\>"** inside a Coach Chat message triggers `POST /api/branch/fork` and transitions straight into this exact Forked Move Strip view (never auto-switching without the user's explicit click).

## 3. Visual Aesthetic & Theme (`Dark Slate Studio + Warm Walnut/Cream Board`)

- **App surfaces**:
  - Canvas background: deep slate (`slate-950` / `#0b1120`)
  - Elevated panels & chat cards: dark slate (`slate-900` / `#0f172a`) with subtle hairline borders (`slate-800` / `#1e293b`)
  - Primary text: warm off-white (`slate-100`); secondary metadata/notation: cool muted slate (`slate-400`)
- **SVG Chess Board**:
  - Light squares: warm cream (`#eddcc4`)
  - Dark squares: warm walnut (`#8b6344`)
  - Inner corner coordinates (`a–h` on bottom rank, `1–8` on left file) colored with inverse square contrast so labels stay legible without adding outer frame bloat
  - Last-move highlight: warm translucent gold (`rgba(234, 179, 8, 0.36)`)
  - Selected piece & legal targets: subtle crisp dot indicators on empty legal squares and corner rings on legal capture squares
  - King in check: distinct crimson radial glow (`rgba(239, 68, 68, 0.65)`)
- **High-Contrast Semantic Accents**:
  - **Plan Mode sandbox & Fallback badges**: Amber (`amber-400` / `amber-500/15` surface)
  - **Playable Sandbox Fork**: Indigo/Violet (`indigo-400` / `indigo-500/15` surface)
  - **Coach SVG Overlay roles**:
    - `threat` / `red`: Rose-red (`#f43f5e`)
    - `vulnerable` / `amber`: Warm amber (`#f59e0b`)
    - `idea` / `green`: Emerald (`#10b981`)
    - `focus` / `blue`: Sky blue (`#38bdf8`)

## 4. Chess UX Ergonomics

- **Evaluation Bar (OFF by default, toggleable)**:
  - Hidden by default so learners calculate on their own rather than watching engine numbers swing; toggled on/off anytime via a header button (persisted in `localStorage`).
  - When toggled ON, renders a slim vertical White/Black proportional bar next to the board driven by `AnalysisEngine`'s White-POV `PackedScore` (`cp` mapped via sigmoid clamp, `mate` pinned to 100% with `M#` label).
- **Captured Pieces & Material Advantage (`+N`)**:
  - Displayed cleanly above and below the board using mini SVG piece silhouettes and net material advantage (`P=1, N=3, B=3, R=5, Q=9`). The Go backend derives captured-piece lists and `material_delta` from the currently displayed FEN and includes them in session/preview payloads so TypeScript never recounts chess material. Values update during historical preview, Plan Mode, and `show_line` replays.
- **Keyboard Shortcuts**:
  - `ArrowLeft` / `ArrowRight`: step backward/forward through the Top Move Strip preview (or step an active **Show me** / `show_line` replay).
  - `Home` / `End`: jump to starting position / return to live position.
  - `Escape`: close the Move/Fork popover, cancel an active `show_line` / **Show me** animation, exit Plan Mode, exit Key Moments review, or exit historical preview back to live.
  - All board/navigation shortcuts MUST ignore key events when focus is inside an `<input>`, `<textarea>`, or `<select>` (e.g., Coach Chat composer or Plan note input).
- **Muteable Audio Cues**:
  - Lightweight synthesized Web Audio API cues (zero external audio asset files) for move, capture, check, castle/promotion, and game over — muted/unmuted anytime via a header toggle persisted in `localStorage`, and degrading silently in headless/test environments without Web Audio.
