package socratichint

import (
	"log/slog"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
)

// Level is a progressive Socratic hint depth (1 = broadest).
type Level int

const (
	Level1 Level = 1
	Level2 Level = 2
	Level3 Level = 3
	MaxLevel Level = 3

	hintAnalysisNodes   = 35000
	nullMoveThreatNodes = 25000
)

const coachModeHint = "hint"

// HintOpts configures GenerateSocraticHint.
type HintOpts struct {
	Level    Level
	Model    string
	Logger   *slog.Logger
	StartFEN string // branch start; empty infers from pos and moveHistory when possible
	Tools    []coachllm.ToolDef
}

// HintResult is the verified or template hint payload.
type HintResult struct {
	coachllm.FallbackResult
	Content   string `json:"content"`
	ToolCalls []coachllm.ToolCall
	Level     Level  `json:"level"`
	Attempts  int    `json:"attempts"`
}

// RevealAnswer is the explicit best-move reveal (not subject to hint leakage rules).
type RevealAnswer struct {
	coachllm.FallbackResult
	Content  string `json:"content"`
	BestSAN  string `json:"best_san"`
	BestUCI  string `json:"best_uci"`
	Attempts int    `json:"attempts"`
}

// HintCandidate is one top MultiPV move with verifier metadata.
type HintCandidate struct {
	SANVariants []string
	UCI         string
	DestSquare  string
	Origin      string
	PieceName   string
	Line        engine.EngineLine
}

// HangingPiece is an attacked, undefended player piece.
type HangingPiece struct {
	Square    string
	PieceName string
}

// ThreatFacts holds deterministic opponent threat extraction.
type ThreatFacts struct {
	LastMoveUCI     string
	LastMoveTargets []string
	Hanging         []HangingPiece
	NullMoveLine    *engine.EngineLine
	NullMovePVUCI   string
}

// HintData is the full verified context for hints and verification.
type HintData struct {
	FEN           string
	Turn          chess.Color
	InCheck       bool
	InRealDanger  bool
	SoleGoodMove  bool
	SharedIdea    string
	Candidates    []HintCandidate
	Threats       ThreatFacts
	DestSquares   map[string]struct{}
	MovedPieces   map[string]struct{}
	SANBlocked    map[string]struct{}
	UCIBlocked    map[string]struct{}
}