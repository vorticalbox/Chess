package play

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/vorticalbox/chess/internal/engine"
)

func levelChoices() []string {
	return engine.LevelNames()
}

func humanColorChoices() []string {
	return []string{"white", "black"}
}

// GenerationBody is the optimistic-lock field shared by mutating routes.
type GenerationBody struct {
	Generation int64 `json:"generation"`
}

func (f *GenerationBody) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Generation, rule.Required))
}

// NewGameRequest is POST /api/new_game input.
type NewGameRequest struct {
	Generation int64  `json:"generation"`
	Color      string `json:"color"`
	Level      string `json:"level"`
}

func (f *NewGameRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.Color, rule.Required, rule.In(humanColorChoices()...)),
		rule.Field(&f.Level, rule.Required, rule.In(levelChoices()...)),
	)
}

// ModelRequest is POST /api/model input.
type ModelRequest struct {
	Generation int64  `json:"generation"`
	Model      string `json:"model"`
}

func (f *ModelRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.Model, rule.Required),
	)
}

// LevelRequest is POST /api/level input.
type LevelRequest struct {
	Generation int64  `json:"generation"`
	Level      string `json:"level"`
}

func (f *LevelRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.Level, rule.Required, rule.In(levelChoices()...)),
	)
}

// MoveRequest is POST /api/move input.
type MoveRequest struct {
	Generation int64  `json:"generation"`
	UCI        string `json:"uci"`
}

func (f *MoveRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.UCI, rule.Required, rule.Min(4), rule.Max(5)),
	)
}

// MoveCoachRequest is POST /api/move/coach input.
type MoveCoachRequest struct {
	Generation int64 `json:"generation"`
	Ply        int64 `json:"ply"`
}

func (f *MoveCoachRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.Ply, rule.Required, rule.Min(1)),
	)
}

// LoadGameRequest is POST /api/games/load input.
type LoadGameRequest struct {
	Generation int64  `json:"generation"`
	GameID     string `json:"game_id"`
}

func (f *LoadGameRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.GameID, rule.Required),
	)
}

// PlanLegalRequest is POST /api/plan/legal input.
type PlanLegalRequest struct {
	Generation int64    `json:"generation"`
	Moves      []string `json:"moves"`
}

func (f *PlanLegalRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
	)
}

// PlanCheckRequest is POST /api/plan/check input.
type PlanCheckRequest struct {
	Generation int64    `json:"generation"`
	Moves      []string `json:"moves"`
	Note       string   `json:"note"`
}

func (f *PlanCheckRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.Moves, rule.Required),
	)
}

// PlanCoachRequest is POST /api/plan/coach input.
type PlanCoachRequest struct {
	Generation int64  `json:"generation"`
	PlanID     string `json:"plan_id"`
	Level      string `json:"level"`
	Model      string `json:"model"`
}

func (f *PlanCoachRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.PlanID, rule.Required),
		rule.Field(&f.Level, rule.Required, rule.In("nudge", "pointer", "answer")),
	)
}

// HintRequest is POST /api/hint input.
type HintRequest struct {
	Generation   int64  `json:"generation"`
	Level        int    `json:"level"`
	RevealAnswer bool   `json:"reveal_answer"`
	Model        string `json:"model"`
}

func (f *HintRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
	)
}

// PlanChatRequest is POST /api/plan/chat input.
type PlanChatRequest struct {
	Generation   int64  `json:"generation"`
	FEN          string `json:"fen"`
	Message      string `json:"message"`
	Model        string `json:"model"`
	RevealAnswer bool   `json:"reveal_answer"`
}

func (f *PlanChatRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.FEN, rule.Required),
		rule.Field(&f.Message, rule.Required, rule.Max(4000)),
	)
}

// BranchForkRequest is POST /api/branch/fork input.
type BranchForkRequest struct {
	Generation     int64    `json:"generation"`
	ParentBranchID string   `json:"parent_branch_id"`
	PlyIndex       int      `json:"ply_index"`
	Label          string   `json:"label"`
	SeedMoves      []string `json:"seed_moves"`
}

func (f *BranchForkRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.ParentBranchID, rule.Required),
	)
}

// BranchSwitchRequest is POST /api/branch/switch input.
type BranchSwitchRequest struct {
	Generation int64  `json:"generation"`
	BranchID   string `json:"branch_id"`
}

func (f *BranchSwitchRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.BranchID, rule.Required),
	)
}

// BranchDeleteRequest is POST /api/branch/delete input.
type BranchDeleteRequest struct {
	Generation int64  `json:"generation"`
	BranchID   string `json:"branch_id"`
}

func (f *BranchDeleteRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Generation, rule.Required),
		rule.Field(&f.BranchID, rule.Required),
	)
}
