package coachuitools

import (
	"encoding/json"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
)

const (
	TypeHighlightSquares = "highlight_squares"
	TypeDrawArrows       = "draw_arrows"
	TypeShowLine         = "show_line"
	TypeOpenFork         = "open_fork"

	ToolHighlightSquares = "highlight_squares"
	ToolDrawArrows       = "draw_arrows"
	ToolShowLine         = "show_line"
	ToolOpenFork         = "open_fork"

	MaxHighlightSquares = 4
	MaxArrows           = 3
	MaxShowLinePlies    = 8
	MaxOpenForkSeeds    = 4
)

// Mode selects which Socratic visual rules apply.
type Mode string

const (
	ModePlanChat    Mode = "plan_chat"
	ModePlanNudge   Mode = "plan_nudge"
	ModePlanPointer Mode = "plan_pointer"
	ModePlanAnswer  Mode = "plan_answer"
	ModeHint        Mode = "hint"
	ModeHintReveal  Mode = "hint_reveal"
)

// HighlightSquaresAction highlights up to four squares on the overlay.
type HighlightSquaresAction struct {
	Type    string   `json:"type"`
	Squares []string `json:"squares"`
	Role    string   `json:"role,omitempty"`
}

// Arrow is one directed annotation between two squares.
type Arrow struct {
	From string `json:"from"`
	To   string `json:"to"`
	Role string `json:"role,omitempty"`
}

// DrawArrowsAction draws up to three SVG arrows.
type DrawArrowsAction struct {
	Type   string  `json:"type"`
	Arrows []Arrow `json:"arrows"`
}

// ShowLineAction attaches a validated replay line for the preview board.
type ShowLineAction struct {
	Type   string               `json:"type"`
	Moves  []string             `json:"moves"`
	Label  string               `json:"label,omitempty"`
	Frames []engine.ReplayFrame `json:"frames"`
}

// OpenForkAction renders a click-to-open sandbox fork button.
type OpenForkAction struct {
	Type      string   `json:"type"`
	Label     string   `json:"label"`
	SeedMoves []string `json:"seed_moves,omitempty"`
	SeedUCI   []string `json:"seed_uci,omitempty"`
}

// UIAction is one validated coach visual DTO for the Play UI.
type UIAction any

// ToolDefinitions returns the four coach visual tools for CoachLLM.
func ToolDefinitions() []coachllm.ToolDef {
	return []coachllm.ToolDef{
		{
			Name:        ToolHighlightSquares,
			Description: "Highlight up to 4 squares on the board (roles: threat, focus, vulnerable).",
			Parameters: json.RawMessage(`{
				"type":"object",
				"properties":{
					"squares":{"type":"array","items":{"type":"string"},"maxItems":4},
					"role":{"type":"string","enum":["threat","focus","vulnerable"]}
				},
				"required":["squares"]
			}`),
		},
		{
			Name:        ToolDrawArrows,
			Description: "Draw up to 3 arrows between squares (roles: threat, idea). from must differ from to.",
			Parameters: json.RawMessage(`{
				"type":"object",
				"properties":{
					"arrows":{"type":"array","maxItems":3,"items":{
						"type":"object",
						"properties":{
							"from":{"type":"string"},
							"to":{"type":"string"},
							"role":{"type":"string","enum":["threat","idea"]}
						},
						"required":["from","to"]
					}}
				},
				"required":["arrows"]
			}`),
		},
		{
			Name:        ToolShowLine,
			Description: "Animate up to 8 legal SAN moves from the current position on the preview board.",
			Parameters: json.RawMessage(`{
				"type":"object",
				"properties":{
					"moves":{"type":"array","items":{"type":"string"},"maxItems":8},
					"label":{"type":"string"}
				},
				"required":["moves"]
			}`),
		},
		{
			Name:        ToolOpenFork,
			Description: "Offer a labeled sandbox fork with up to 4 optional seed moves in SAN (user must click to open).",
			Parameters: json.RawMessage(`{
				"type":"object",
				"properties":{
					"label":{"type":"string"},
					"seed_moves":{"type":"array","items":{"type":"string"},"maxItems":4}
				},
				"required":["label"]
			}`),
		},
	}
}