package engine

import (
	"errors"

	"github.com/corentings/chess/v3"
)

const (
	// DefaultAnalysisNodes is the search budget for TopMoves, EvaluateMove,
	// EvaluateBoard, plan checks, and MultiPV-3 hints when the caller does
	// not override nodes.
	DefaultAnalysisNodes = 35000

	// DefaultNullMoveNodes is the search budget for NullMoveThreat when the
	// caller does not override nodes.
	DefaultNullMoveNodes = 25000
)

// Bound values reported on EngineLine. They match UCI score bound tokens.
const (
	BoundExact = "exact"
	BoundLower = "lower"
	BoundUpper = "upper"
)

// ErrEngineClosed is returned by engine methods after Close. Recovery must
// not respawn Stockfish once the engine has been closed.
var ErrEngineClosed = errors.New("engine closed")

// PackedScore is a normalized engine score. Exactly one of CP or Mate is set
// for a valid score: CP is centipawns, Mate is signed mate-in-N (positive
// means the scored side mates).
type PackedScore struct {
	CP   *int
	Mate *int
}

// EngineLine is one MultiPV candidate returned by TopMoves and EvaluateMove.
// Score is from the side to move; ScoreWhite is White-POV. PV holds UCI
// moves; SAN holds the same line in SAN, generated on a position copy.
type EngineLine struct {
	Score      PackedScore
	ScoreWhite PackedScore
	Depth      int
	Nodes      int
	Bound      string
	PV         []string
	SAN        []string
}

// BoardEval is the EvaluateBoard result. Score is White-POV. When the game
// is over, Terminal is true and Outcome/Method come from
// corentings/chess/v3 Position.Outcome and Position.Method.
type BoardEval struct {
	Score    PackedScore
	Terminal bool
	Outcome  chess.Outcome
	Method   chess.Method
}

// MoveGrade is the ClassifyMove result. Code is one of best, excellent,
// good, inaccuracy, mistake, or blunder. LossCP is clamped to >= 0.
type MoveGrade struct {
	Code   string
	Label  string
	LossCP int
}

// OpponentConfig is the strength configuration for OpponentEngine.Configure
// and OpponentEngine.PlayMove. Phase 10 adaptive configs fill the same
// struct, including MultiPV, SoftPick, and TemperatureCP.
//
// SkillLevel is a pointer so Skill Level 0 (beginner) is distinct from an
// unset skill option. A nil SkillLevel means do not send Skill Level;
// a non-nil pointer, including a pointer to 0, means apply that value.
type OpponentConfig struct {
	// Preset is the named level (beginner, casual, club, intermediate,
	// advanced, master, max) or empty for a custom adaptive config.
	Preset string
	// Elo is the canonical target Elo for this config (for example 800
	// for beginner). It is independent of UCIElo.
	Elo int
	// SkillLevel is Stockfish Skill Level. Nil means unset; a pointer to
	// 0 is a real beginner value and must be applied.
	SkillLevel *int
	Depth      int
	Nodes      int
	MultiPV    int
	SoftPick   bool
	// TemperatureCP is the soft-pick temperature in centipawns. Higher
	// values flatten candidate weights. Used only when SoftPick is true.
	TemperatureCP    int
	UCILimitStrength bool
	UCIElo           int
}

// OpponentMoveResult is the PlayMove result. Move is a legal chess move.
// ScoreWhite is the optional White-POV evaluation of the resulting position.
type OpponentMoveResult struct {
	Move       *chess.Move
	ScoreWhite *PackedScore
}

// ReplayFrame is one ply of a LineFrames replay. From, To, and CheckSquare
// are algebraic square names (CheckSquare is empty when the side to move is
// not in check). FEN is the position after the move.
type ReplayFrame struct {
	UCI         string `json:"uci"`
	SAN         string `json:"san"`
	From        string `json:"from"`
	To          string `json:"to"`
	FEN         string `json:"fen"`
	CheckSquare string `json:"check_square"`
}
