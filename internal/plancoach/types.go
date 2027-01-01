package plancoach

import (
	"log/slog"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// Level is a plan coaching disclosure step.
type Level string

const (
	LevelNudge   Level = "nudge"
	LevelPointer Level = "pointer"
	LevelAnswer  Level = "answer"
)

// ConsequenceClass describes what goes wrong at nudge level.
type ConsequenceClass string

const (
	ConsequenceCapture       ConsequenceClass = "capture"
	ConsequenceCheck         ConsequenceClass = "check"
	ConsequenceStrongerReply ConsequenceClass = "stronger_reply"
	ConsequencePlanHolds     ConsequenceClass = "plan_holds"
)

// CreditPly is a sound player ply before the break.
type CreditPly struct {
	SAN       string
	GradeCode string
}

// PlanCoachFacts is verified context for prompts, templates, and verification.
type PlanCoachFacts struct {
	Result       plancheck.Result
	PlanMovesUCI []string

	Holds            bool
	BreakPly         int // -1 when Holds
	BreakKind        string
	BreakPlayerSAN   string
	BreakPlayerUCI   string
	TroublePiece     string
	TroubleFrom      string
	TroubleTo        string
	Punishing        *plancheck.PunishingFacts
	ConsequenceClass ConsequenceClass

	BestSAN             string
	BestUCI             string
	BestOrigin          string
	BestDest            string
	BestPiece           string
	BestIsCapture       bool
	BestCapturedPiece   string
	BestPV              []string
	MissedOpponentReply string // SAN when break is hopeful_opponent_move

	CreditPlies []CreditPly
	PlanFENs    []string
	Note        string
}

// CoachOpts configures CoachPlan.
type CoachOpts struct {
	Model  string
	Logger *slog.Logger
	Tools  []coachllm.ToolDef
}

// CoachResult is the outcome of CoachPlan.
type CoachResult struct {
	Content        string
	ToolCalls      []coachllm.ToolCall
	Fallback       bool
	FallbackReason string
	Attempts       int
}