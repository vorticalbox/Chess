# Tasks: Core Play Web Application and Interactive SVG Board

## 1. Laravel Go Play Session and Routes

- [ ] 1.1 Implement `ChessCoachSession` (injectable `AnalysisEngine`, `OpponentEngine`, `CoachStore`, `CoachLLM`) wired into Laravel Go services and routes: Inertia `GET /`, `GET /api/status`, `POST /api/new_game`, `POST /api/move` (grading via `AnalysisEngine` + `ClassifyMove`, opponent reply via `OpponentEngine`, SQLite persistence), `POST /api/move/coach` (grounded single-move commentary via `CoachLLM` with verification, 1 retry, and labeled deterministic template fallback), `POST /api/undo`, `POST /api/resign`, `POST /api/draw` (automatic draw claims + Stockfish-gated mutual draw agreement), `GET /api/games`, `POST /api/games/load`, `GET /api/profile`, and `GET /api/pgn`, with automatic startup resume via `store.LatestActiveGame`.
- [ ] 1.2 Add full-stack Laravel Go `go test -race` feature tests using `FakeAnalysisEngine`, `FakeOpponentEngine`, and isolated SQLite covering startup auto-resume across restarts, human moves + grading + opponent replies, pawn promotion UCI, undo, resign, automatic & Stockfish-gated draw offers, Saved Games list/load, stale `generation` rejection, PGN export round-trip parsing with `corentings/chess/v3`, and offline no-LLM fallback visibility.

## 2. Inertia + React + TypeScript SVG Play UI

- [ ] 2.1 Build the React + TypeScript + Tailwind Play UI via Inertia following `openspec/ui-design.md` (Dark Slate Studio + Warm Walnut/Cream board, horizontal Past Moves strip across the top with click-to-preview, 2-column Board-left + Coach-right workspace): reusable SVG `<ChessBoard>` (click-to-move, drag-and-drop, board flip, check highlight, coordinate projection, piece-glide animation, non-destructive `previewState`), pawn promotion piece picker (`Q/R/B/N`), toggleable Eval Bar (OFF by default), captured pieces & material delta strips, keyboard shortcuts (`ArrowLeft`/`ArrowRight`/`Home`/`End`/`Esc`), muteable Web Audio cues, coaching feed with plain fallback badges (`fallback` + `fallback_reason`), **New Game**, **Undo**, **Resign**, **Draw**, Saved Games / Resume picker, difficulty & model selectors honoring `LLM_MODEL`, and Copy/Download PGN.
- [ ] 2.2 Add TypeScript/React frontend unit tests covering board coordinate mapping, top move strip click-to-preview, promotion picker detection, keyboard shortcuts (ignoring focused text inputs), eval bar default-hidden toggle, captured pieces delta, generation staleness guards, Resign/Draw state handling, Saved Games loading, and plain fallback badge rendering.

## 3. Documentation and Verification

- [ ] 3.1 Update project documentation with Go 1.27+, Node/Vite, and Stockfish setup, launch instructions, and Play UI overview.
- [ ] 3.2 Run `go test -race ./...` and the frontend TypeScript test/typecheck/build suite and verify end-to-end Play functionality (including with no LLM running) before stopping for user review.
