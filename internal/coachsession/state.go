package coachsession

import (
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

// LegalMoveOption is one legal target from a source square.
type LegalMoveOption struct {
	To        string `json:"to"`
	UCI       string `json:"uci"`
	Promotion string `json:"promotion,omitempty"`
}

// MaterialSnapshot is engine.Material exposed as JSON for live board and history frames.
type MaterialSnapshot struct {
	WhiteCaptured []string `json:"white_captured"`
	BlackCaptured []string `json:"black_captured"`
	WhiteMaterial int      `json:"white_material"`
	BlackMaterial int      `json:"black_material"`
	WhiteDelta    int      `json:"white_delta"`
	BlackDelta    int      `json:"black_delta"`
	MaterialDelta int      `json:"material_delta"`
}

// BoardEval is White-POV board evaluation for the eval bar.
type BoardEval struct {
	CP       *int   `json:"cp,omitempty"`
	Mate     *int   `json:"mate,omitempty"`
	Terminal bool   `json:"terminal"`
	Outcome  string `json:"outcome,omitempty"`
	Method   string `json:"method,omitempty"`
}

// LastMove describes the most recent half-move on the live board.
type LastMove struct {
	From string `json:"from"`
	To   string `json:"to"`
	UCI  string `json:"uci,omitempty"`
	SAN  string `json:"san,omitempty"`
}

// HistoryFrame is one ply (frame index equals locked half-move ply).
type HistoryFrame struct {
	Ply      int              `json:"ply"`
	FEN      string           `json:"fen"`
	SAN      string           `json:"san,omitempty"`
	UCI      string           `json:"uci,omitempty"`
	From     string           `json:"from,omitempty"`
	To       string           `json:"to,omitempty"`
	Role     string           `json:"role,omitempty"`
	BranchID string           `json:"branch_id,omitempty"`
	Material MaterialSnapshot `json:"material"`
}

// CoachCard merges move_grade metrics and coach commentary at one ply_index.
type CoachCard struct {
	PlyIndex       int64  `json:"ply_index"`
	GradeCode      string `json:"grade_code,omitempty"`
	LossCP         *int64 `json:"loss_cp,omitempty"`
	PlayedSAN      string `json:"played_san,omitempty"`
	PlayedUCI      string `json:"played_uci,omitempty"`
	Content        string `json:"content,omitempty"`
	Fallback       bool   `json:"fallback,omitempty"`
	FallbackReason string `json:"fallback_reason,omitempty"`
}

// GameMeta is nested active game metadata mirrored in status payloads.
type GameMeta struct {
	ID             string  `json:"id"`
	LevelKey       string  `json:"level_key"`
	HumanColor     string  `json:"human_color"`
	Status         string  `json:"status"`
	Result         *string `json:"result,omitempty"`
	Termination    *string `json:"termination,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	ActiveBranchID string  `json:"active_branch_id"`
}

// RuntimeInfo holds read-only settings echoed at the top level of status/profile.
type RuntimeInfo struct {
	StockfishPath  string
	StockfishFound bool
	CoachDBPath    string
	LLMAPI         string
}

// LevelOption is one difficulty preset for the UI.
type LevelOption struct {
	Key       string `json:"key"`
	TargetElo int    `json:"target_elo"`
}

// Status is the full play snapshot (GET /api/status, move responses, InitialProps).
type Status struct {
	FEN            string                       `json:"fen"`
	LegalMoves     map[string][]LegalMoveOption `json:"legal_moves"`
	Generation     int64                        `json:"generation"`
	AllowAnswer    bool                         `json:"allow_answer"`
	HumanColor     string                       `json:"human_color"`
	Status         string                       `json:"status"`
	Result         *string                      `json:"result,omitempty"`
	Termination    *string                      `json:"termination,omitempty"`
	Material       MaterialSnapshot             `json:"material"`
	BoardEval      BoardEval                    `json:"board_eval"`
	Game           GameMeta                     `json:"game"`
	ForkPly        int                          `json:"fork_ply"`
	MainlinePrefix []HistoryFrame               `json:"mainline_prefix"`
	History        []HistoryFrame               `json:"history"`
	SandboxFinished bool                        `json:"sandbox_finished"`
	SandboxResult   *string                     `json:"sandbox_result,omitempty"`
	SandboxTermination *string                  `json:"sandbox_termination,omitempty"`
	CoachingCards  []CoachCard                  `json:"coaching_cards"`
	Branches       []coachstore.GameBranch      `json:"branches"`
	Plans          []coachstore.PlanBranch      `json:"plans"`
	Chat           []coachstore.ChatMessage     `json:"chat"`
	UndoEnabled    bool                         `json:"undo_enabled"`
	CanOfferDraw   bool                         `json:"can_offer_draw"`
	CanPlan        bool                         `json:"can_plan"`
	CanHint        bool                         `json:"can_hint"`
	LastMove       *LastMove                    `json:"last_move,omitempty"`
	CheckSquare    string                       `json:"check_square,omitempty"`
	LLMAPI         string                       `json:"llm_api"`
	DefaultModel   string                       `json:"default_model"`
	Model          string                       `json:"model"`
	Models         []string                     `json:"models"`
	Levels         []LevelOption                `json:"levels"`
	StockfishPath  string                       `json:"stockfish_path"`
	StockfishFound bool                         `json:"stockfish_found"`
	CoachDBPath    string                       `json:"coach_db_path"`
}

// MoveGradeResult is returned synchronously from PlayMove.
type MoveGradeResult struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	LossCP int    `json:"loss_cp"`
	Ply    int64  `json:"ply"`
}

// MoveResult wraps the grade plus the full updated status.
type MoveResult struct {
	Grade  MoveGradeResult `json:"grade"`
	Status Status          `json:"status"`
}

// DrawResult is the JSON body for draw offers.
type DrawResult struct {
	Accepted bool   `json:"accepted"`
	Status   Status `json:"status,omitempty"`
}

// ProfileResponse is GET /api/profile with learner fields at the top level.
type ProfileResponse struct {
	coachstore.LearnerProfile
	coachstore.ProfileCounts `json:",inline"`
	StockfishPath            string   `json:"stockfish_path,omitempty"`
	StockfishFound           bool     `json:"stockfish_found"`
	CoachDBPath              string   `json:"coach_db_path,omitempty"`
	LLMAPI                   string   `json:"llm_api,omitempty"`
	Model                    string   `json:"model"`
	Models                   []string `json:"models"`
}

// cloneSlice returns a non-nil JSON array (empty slice when v is nil or empty).
func cloneSlice[T any](v []T) []T {
	out := make([]T, 0, len(v))
	return append(out, v...)
}

func materialJSON(m engine.Material, humanIsWhite bool) MaterialSnapshot {
	_ = humanIsWhite // captured strips are always White/Black lists; delta is White POV.
	return MaterialSnapshot{
		WhiteCaptured: cloneSlice(m.WhiteCaptured),
		BlackCaptured: cloneSlice(m.BlackCaptured),
		WhiteMaterial: m.WhiteMaterial,
		BlackMaterial: m.BlackMaterial,
		WhiteDelta:    m.WhiteDelta,
		BlackDelta:    m.BlackDelta,
		MaterialDelta: m.WhiteDelta,
	}
}
