package coachstore

import "go.laravel.com/model"

// LearnerProfile is the singleton learner_profile row (id=1).
type LearnerProfile struct {
	model.Model

	ID                  int64   `json:"id"`
	EstimatedElo        int64   `json:"estimated_elo" db:",default"`
	RatingRd            float64 `json:"rating_rd" db:",default"`
	AdaptiveEnabled     int64   `json:"adaptive_enabled" db:",default"`
	TargetLevelJSON     *string `json:"target_level_json"`
	OnboardingCompleted int64   `json:"onboarding_completed" db:",default"`
	FocusSummaryJSON    *string `json:"focus_summary_json"`
	UpdatedAt           string  `json:"updated_at"`
}

func (LearnerProfile) TableName() string { return "learner_profile" }

// Game is one games row. Status is active, completed, or reserved abandoned.
type Game struct {
	model.Model

	ID             string  `json:"id"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	HumanColor     string  `json:"human_color"`
	LevelKey       string  `json:"level_key"`
	TargetElo      *int64  `json:"target_elo"`
	Status         string  `json:"status"`
	Result         *string `json:"result"`
	Termination    *string `json:"termination"`
	ActiveBranchID string  `json:"active_branch_id" db:",default"`
	PGNSnapshot    string  `json:"pgn_snapshot" db:",default"`
}

func (Game) TableName() string { return "games" }

// GameBranch is one game_branches row. The primary key is (game_id, id);
// callers must always look up, update, and delete with both columns.
type GameBranch struct {
	model.Model

	GameID           string  `json:"game_id"`
	ID               string  `json:"id"`
	ParentBranchID   *string `json:"parent_branch_id"`
	ForkPly          int64   `json:"fork_ply" db:",default"`
	Label            string  `json:"label"`
	StartFEN         string  `json:"start_fen"`
	RootMovesUCIJSON string  `json:"root_moves_uci_json" db:"root_moves_uci_json"`
	HistoryJSON      string  `json:"history_json"`
	Result           *string `json:"result,omitempty"`
	Termination      *string `json:"termination,omitempty"`
}

func (GameBranch) TableName() string { return "game_branches" }

// PlanBranch is one plan_branches row anchored to (game_id, branch_id).
type PlanBranch struct {
	model.Model

	ID           string `json:"id"`
	GameID       string `json:"game_id"`
	BranchID     string `json:"branch_id"`
	PlyIndex     int64  `json:"ply_index"`
	StartFEN     string `json:"start_fen"`
	MovesUCIJSON string `json:"moves_uci_json" db:"moves_uci_json"`
	MovesSANJSON string `json:"moves_san_json" db:"moves_san_json"`
	Note         string `json:"note" db:",default"`
	Holds        int64  `json:"holds"`
	BreakPly     *int64 `json:"break_ply"`
	ResultJSON   string `json:"result_json"`
	CreatedAt    string `json:"created_at"`
}

func (PlanBranch) TableName() string { return "plan_branches" }

// ChatMessage is one chat_messages row.
type ChatMessage struct {
	model.Model

	ID             int64  `json:"id"`
	GameID         string `json:"game_id"`
	BranchID       string `json:"branch_id" db:",default"`
	PlyIndex       int64  `json:"ply_index" db:",default"`
	FEN            string `json:"fen"`
	Role           string `json:"role"`
	Content        string `json:"content"`
	UIActionsJSON  string `json:"ui_actions_json" db:",default"`
	Fallback       int64  `json:"fallback" db:",default"`
	FallbackReason string `json:"fallback_reason" db:",default"`
	CreatedAt      string `json:"created_at"`
}

func (ChatMessage) TableName() string { return "chat_messages" }

// CoachingMetric is one coaching_metrics row.
type CoachingMetric struct {
	model.Model

	ID         int64   `json:"id"`
	GameID     string  `json:"game_id"`
	BranchID   string  `json:"branch_id" db:",default"`
	CreatedAt  string  `json:"created_at"`
	Kind       string  `json:"kind"`
	Ply        *int64  `json:"ply"`
	LossCP     *int64  `json:"loss_cp"`
	GradeCode  *string `json:"grade_code"`
	Motif      *string `json:"motif"`
	DetailJSON string  `json:"detail_json" db:",default"`
}

func (CoachingMetric) TableName() string { return "coaching_metrics" }

// LessonProgress is one lesson_progress row. The table primary key is
// lesson_id; the model's ID field maps to that column so Laravel's ID-keyed
// helpers address the correct row.
type LessonProgress struct {
	model.Model

	ID          string  `json:"lesson_id" db:"lesson_id"`
	Status      string  `json:"status" db:",default"`
	Attempts    int64   `json:"attempts" db:",default"`
	CompletedAt *string `json:"completed_at"`
	DetailJSON  string  `json:"detail_json" db:",default"`
}

func (LessonProgress) TableName() string { return "lesson_progress" }
