// Package engine is the Phase 1 chess-engine abstraction layer.
//
// AnalysisEngine and OpponentEngine are the concurrency-safe contracts later
// phases use for full-strength analysis and strength-limited opponent play.
// Shared types in this package carry packed scores, MultiPV lines, board
// evaluations, move grades, opponent configs, and replay frames. Chess truth
// stays in Go (github.com/corentings/chess/v3) and Stockfish; callers never
// duplicate those rules.
//
// Default search budgets are DefaultAnalysisNodes (35000) for TopMoves,
// EvaluateMove, and EvaluateBoard, and DefaultNullMoveNodes (25000) for
// NullMoveThreat. After Close, engine methods return ErrEngineClosed.
package engine
