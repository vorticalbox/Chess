package coachstore

import "time"

const (
	// GameStatusActive is an unfinished, resumable game. LatestActiveGame
	// selects only this status. v1 keeps unfinished games active.
	GameStatusActive = "active"
	// GameStatusCompleted is a finished game (checkmate, draw, resign, and
	// the other design.md terminations).
	GameStatusCompleted = "completed"
	// GameStatusAbandoned is reserved and unused in v1. CoachStore still
	// persists the value if a caller writes it.
	GameStatusAbandoned = "abandoned"

	// MainBranchID is the required mainline branch identifier.
	MainBranchID = "main"
	// MainBranchLabel is the default label for the mainline branch.
	MainBranchLabel = "Main line"

	// StandardStartFEN is the standard chess start position. CoachStore
	// stores this as an opaque string and does not parse chess rules.
	StandardStartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	// MetricKindMoveGrade is a per-move Stockfish grade metric.
	MetricKindMoveGrade = "move_grade"
	// MetricKindPlanCheck is a verified plan-branch check metric.
	MetricKindPlanCheck = "plan_check"
	// MetricKindGameSummary is an end-of-game rating / ACPL summary metric.
	MetricKindGameSummary = "game_summary"
)

// LoadedGame is the full game aggregate returned by LoadGame and
// LatestActiveGame: the games row plus every branch, plan, and chat message.
type LoadedGame struct {
	Game     Game
	Branches []GameBranch  // every branch for the game, including "main"
	Plans    []PlanBranch  // every plan_branches row for the game
	Chat     []ChatMessage // every game-scoped chat_messages row, ordered by id ASC
}

// ProfileCounts is the locked learner-profile summary. Abandoned games are
// excluded from both CompletedGames and ActiveGames.
type ProfileCounts struct {
	CompletedGames     int64 `json:"completed_games"`
	ActiveGames        int64 `json:"active_games"`
	MoveGradeMetrics   int64 `json:"move_grade"`
	PlanCheckMetrics   int64 `json:"plan_check"`
	GameSummaryMetrics int64 `json:"game_summary"`
}

// FormatTimestamp returns t as an RFC3339 UTC string suitable for TEXT
// timestamp columns.
func FormatTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// NowTimestamp returns the current time as an RFC3339 UTC string.
func NowTimestamp() string {
	return FormatTimestamp(time.Now())
}
