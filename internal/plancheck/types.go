package plancheck

// Result is the deterministic outcome of CheckPlan.
type Result struct {
	StartFEN          string        `json:"start_fen"`
	HumanColor        string        `json:"human_color"`
	Note              string        `json:"note"`
	Holds             bool          `json:"holds"`
	BreakPly          *int          `json:"break_ply"`
	BreakKind         string        `json:"break_kind"`
	OpponentHadBetter bool          `json:"opponent_had_better"`
	Summary           string        `json:"summary"`
	Plies             []PlyResult   `json:"plies"`
	MoveVerdicts      []string      `json:"move_verdicts"`
	ShowMe            ShowMePayload `json:"show_me"`
}

// PlyResult is one half-move in the submitted plan.
type PlyResult struct {
	PlyIndex          int               `json:"ply_index"`
	UCI               string            `json:"uci"`
	SAN               string            `json:"san"`
	Side              string            `json:"side"`
	GradeCode         string            `json:"grade_code"`
	GradeLabel        string            `json:"grade_label"`
	LossCP            int               `json:"loss_cp"`
	OppClass          string            `json:"opp_class"`
	RefutationUCI     string            `json:"refutation_uci"`
	RefutationSAN     string            `json:"refutation_san"`
	RefutationLineSAN []string          `json:"refutation_line_san"`
	RefutationFrames  []ReplayFrameJSON `json:"refutation_frames"`
	NetMaterialChange int               `json:"net_material_change"`
	PunishingFacts    *PunishingFacts   `json:"punishing_facts"`
	BestReplyUCI      string            `json:"best_reply_uci"`
	BestReplySAN      string            `json:"best_reply_san"`
	BestReplyLineSAN  []string          `json:"best_reply_line_san"`
	BestReplyFrames   []ReplayFrameJSON `json:"best_reply_frames"`
	PlanVsBest        string            `json:"plan_vs_best"`
}

// PunishingFacts describes the refuting piece after a losing player move.
type PunishingFacts struct {
	Piece         string `json:"piece"`
	FromSquare    string `json:"from_square"`
	ToSquare      string `json:"to_square"`
	IsCapture     bool   `json:"is_capture"`
	CapturedPiece string `json:"captured_piece"`
	GivesCheck    bool   `json:"gives_check"`
	WasLastToMove *bool  `json:"was_last_to_move"`
}

// ShowMePayload holds replay frames for the plan UI.
type ShowMePayload struct {
	PlanFrames       []ReplayFrameJSON `json:"plan_frames"`
	RefutationFrames []ReplayFrameJSON `json:"refutation_frames"`
}

// ReplayFrameJSON mirrors engine.ReplayFrame for JSON responses.
type ReplayFrameJSON struct {
	UCI         string `json:"uci"`
	SAN         string `json:"san"`
	From        string `json:"from"`
	To          string `json:"to"`
	FEN         string `json:"fen"`
	CheckSquare string `json:"check_square"`
}
