package play

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/services"
)

func sessionFrom(r *web.Request) *coachsession.ChessCoachSession {
	return services.From(r.Context()).Session
}

// Status returns the live play snapshot JSON.
func Status(r *web.Request) *web.Response {
	st, err := sessionFrom(r).Status(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(st)
}

// ListGames returns saved games for the drawer.
func ListGames(r *web.Request) *web.Response {
	games, err := sessionFrom(r).ListGames(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"games": games})
}

// Profile returns the learner profile summary and runtime settings fields.
func Profile(r *web.Request) *web.Response {
	prof, err := sessionFrom(r).Profile(r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(prof)
}

// PGN exports the active game as plain text.
func PGN(r *web.Request) *web.Response {
	text, err := sessionFrom(r).ExportPGN()
	if err != nil {
		return respondSessionErr(err)
	}
	return web.Text(text)
}

// NewGame starts or reuses a game with the requested color and level.
func NewGame(r *web.Request) *web.Response {
	form, err := r.Validate[NewGameRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).NewGame(r.Context(), form.Generation, form.Color, form.Level)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// SetModel switches the active coach LLM model.
func SetModel(r *web.Request) *web.Response {
	form, err := r.Validate[ModelRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).SetModel(r.Context(), form.Generation, form.Model)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// SetLevel updates the active game difficulty and reconfigures the opponent.
func SetLevel(r *web.Request) *web.Response {
	form, err := r.Validate[LevelRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).SetLevel(r.Context(), form.Generation, form.Level)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// Move plays a human UCI move and returns grading plus updated status.
func Move(r *web.Request) *web.Response {
	form, err := r.Validate[MoveRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).PlayMove(r.Context(), form.Generation, form.UCI)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// MoveCoach generates grounded commentary for a completed human ply.
func MoveCoach(r *web.Request) *web.Response {
	form, err := r.Validate[MoveCoachRequest]()
	if err != nil {
		return web.Fail(err)
	}
	card, err := sessionFrom(r).MoveCoach(r.Context(), form.Generation, form.Ply)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(card)
}

// Undo rewinds the last ply pair and trims persisted coach data.
func Undo(r *web.Request) *web.Response {
	form, err := r.Validate[GenerationBody]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).Undo(r.Context(), form.Generation)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// Resign completes the active game for the opponent's win.
func Resign(r *web.Request) *web.Response {
	form, err := r.Validate[GenerationBody]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).Resign(r.Context(), form.Generation)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// Draw claims or offers a draw on the active game.
func Draw(r *web.Request) *web.Response {
	form, err := r.Validate[GenerationBody]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).Draw(r.Context(), form.Generation)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// PlanLegal returns legal moves on a planning-board copy.
func PlanLegal(r *web.Request) *web.Response {
	form, err := r.Validate[PlanLegalRequest]()
	if err != nil {
		return web.Fail(err)
	}
	moves := form.Moves
	if moves == nil {
		moves = []string{}
	}
	res, err := sessionFrom(r).PlanLegalMoves(r.Context(), form.Generation, moves)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// CheckPlan evaluates a hypothetical plan without mutating live play.
func CheckPlan(r *web.Request) *web.Response {
	form, err := r.Validate[PlanCheckRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).CheckPlan(r.Context(), form.Generation, form.Moves, form.Note)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// PlanCoach returns progressive coaching for a cached plan check.
func PlanCoach(r *web.Request) *web.Response {
	form, err := r.Validate[PlanCoachRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).PlanCoach(r.Context(), form.Generation, form.PlanID, form.Level, form.Model)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// Hint returns a Socratic hint or reveals the best move on the live position.
func Hint(r *web.Request) *web.Response {
	form, err := r.Validate[HintRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).SocraticHint(r.Context(), form.Generation, form.Level, form.RevealAnswer, form.Model)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// PlanChat returns grounded conversational plan coaching for the live position.
func PlanChat(r *web.Request) *web.Response {
	form, err := r.Validate[PlanChatRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := sessionFrom(r).PlanChat(r.Context(), form.Generation, form.FEN, form.Message, form.Model, form.RevealAnswer)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(res)
}

// BranchFork creates a playable sandbox branch from a parent ply.
func BranchFork(r *web.Request) *web.Response {
	form, err := r.Validate[BranchForkRequest]()
	if err != nil {
		return web.Fail(err)
	}
	seed := form.SeedMoves
	if seed == nil {
		seed = []string{}
	}
	st, err := sessionFrom(r).Fork(r.Context(), form.Generation, form.ParentBranchID, form.PlyIndex, form.Label, seed)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// BranchSwitch activates another saved branch without deleting it.
func BranchSwitch(r *web.Request) *web.Response {
	form, err := r.Validate[BranchSwitchRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).SwitchBranch(r.Context(), form.Generation, form.BranchID)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// BranchDelete removes a fork subtree from the game.
func BranchDelete(r *web.Request) *web.Response {
	form, err := r.Validate[BranchDeleteRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).DeleteBranch(r.Context(), form.Generation, form.BranchID)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

// LoadGame switches the session to a saved game aggregate.
func LoadGame(r *web.Request) *web.Response {
	form, err := r.Validate[LoadGameRequest]()
	if err != nil {
		return web.Fail(err)
	}
	st, err := sessionFrom(r).LoadGame(r.Context(), form.Generation, form.GameID)
	if err != nil {
		return respondSessionErr(err)
	}
	return web.JSON(st)
}

func respondSessionErr(err error) *web.Response {
	if errors.Is(err, coachsession.ErrStaleGeneration) {
		return web.Abortf(http.StatusBadRequest, "stale generation: refresh status and try again")
	}
	if errors.Is(err, coachsession.ErrGameCompleted) {
		return web.Abortf(http.StatusConflict, "game is already completed")
	}
	if errors.Is(err, coachsession.ErrIllegalMove) {
		return web.Abortf(http.StatusBadRequest, "illegal move")
	}
	if errors.Is(err, coachsession.ErrUndoNotAllowed) {
		return web.Abortf(http.StatusBadRequest, "undo is not allowed right now")
	}
	if errors.Is(err, coachsession.ErrNoActiveGame) {
		return web.Abortf(http.StatusBadRequest, "no active game")
	}
	if errors.Is(err, coachsession.ErrNotHumanTurn) {
		return web.Abortf(http.StatusBadRequest, "plan check is only allowed on your turn")
	}
	if errors.Is(err, coachsession.ErrInvalidPlanLength) {
		return web.Abortf(http.StatusBadRequest, "plan must contain between 1 and 8 moves")
	}
	if errors.Is(err, coachsession.ErrPlanTooManyPlies) {
		return web.Abortf(http.StatusBadRequest, "plan cannot exceed 8 moves")
	}
	if errors.Is(err, coachsession.ErrPlanGameAlreadyOver) {
		return web.Abortf(http.StatusBadRequest, "plan cannot continue after the game is over")
	}
	if errors.Is(err, coachsession.ErrUnknownPlanID) {
		return web.Abortf(http.StatusBadRequest, "unknown plan_id")
	}
	if errors.Is(err, coachsession.ErrInvalidPlanCoachLevel) {
		return web.Abortf(http.StatusBadRequest, "invalid plan coach level")
	}
	if errors.Is(err, coachsession.ErrInvalidHintLevel) {
		return web.Abortf(http.StatusBadRequest, "invalid hint level")
	}
	if errors.Is(err, coachsession.ErrMismatchedFEN) {
		return web.Abortf(http.StatusBadRequest, "fen does not match live board")
	}
	if errors.Is(err, coachsession.ErrForkLimit) {
		return web.Abortf(http.StatusBadRequest, "at most 20 forks per game")
	}
	if errors.Is(err, coachsession.ErrSandboxFinished) {
		return web.Abortf(http.StatusConflict, "sandbox fork is finished")
	}
	if errors.Is(err, coachsession.ErrInvalidBranch) {
		return web.Abortf(http.StatusBadRequest, "invalid branch")
	}
	if errors.Is(err, coachsession.ErrInvalidForkPly) {
		return web.Abortf(http.StatusBadRequest, "invalid fork ply")
	}
	if errors.Is(err, coachsession.ErrMissingParentBranchID) {
		return web.Abortf(http.StatusBadRequest, "parent_branch_id is required")
	}
	return web.Fail(err)
}
