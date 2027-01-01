package coachsession

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"
	"github.com/google/uuid"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
)

const maxPlanCacheEntries = 20
const maxPlanNoteLen = 2000

type cachedPlanCheck struct {
	Generation int64
	AnchorPly  int64
	Note       string
	Result     plancheck.Result
	CoachFacts *plancoach.PlanCoachFacts
}

// PlanLegalResponse is POST /api/plan/legal success JSON.
type PlanLegalResponse struct {
	FEN         string                       `json:"fen"`
	Turn        string                       `json:"turn"`
	LastMove    *LastMove                    `json:"last_move"`
	CheckSquare string                       `json:"check_square"`
	LegalMoves  map[string][]LegalMoveOption `json:"legal_moves"`
	PlyCount    int                          `json:"ply_count"`
	SANList     []string                     `json:"san_list"`
	IsGameOver  bool                         `json:"is_game_over"`
	Termination string                       `json:"termination"`
	Material    MaterialSnapshot             `json:"material"`
}

// PlanCheckResponse is POST /api/plan/check success JSON.
type PlanCheckResponse struct {
	PlanID            string                  `json:"plan_id"`
	AnchorPly         int64                   `json:"anchor_ply"`
	StartFEN          string                  `json:"start_fen"`
	HumanColor        string                  `json:"human_color"`
	Note              string                  `json:"note"`
	Holds             bool                    `json:"holds"`
	BreakPly          *int                    `json:"break_ply"`
	BreakKind         *string                 `json:"break_kind"`
	OpponentHadBetter bool                    `json:"opponent_had_better"`
	Summary           string                  `json:"summary"`
	Plies             []plancheck.PlyResult   `json:"plies"`
	MoveVerdicts      []string                `json:"move_verdicts"`
	ShowMe            plancheck.ShowMePayload `json:"show_me"`
}

// PlanLegalMoves validates a planning prefix and returns board state on a copy.
func (s *ChessCoachSession) PlanLegalMoves(ctx context.Context, generation int64, moves []string) (PlanLegalResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return PlanLegalResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return PlanLegalResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		return PlanLegalResponse{}, ErrGameCompleted
	}
	if len(moves) > 8 {
		return PlanLegalResponse{}, ErrPlanTooManyPlies
	}
	moves = cloneSlice(moves)

	g, sanList, last, err := s.replayPlanMovesOnCopy(moves)
	if err != nil {
		return PlanLegalResponse{}, err
	}
	return s.planLegalFromGame(g, len(moves), sanList, last)
}

// CheckPlan evaluates a submitted plan on a board copy without mutating live play.
func (s *ChessCoachSession) CheckPlan(ctx context.Context, generation int64, moves []string, note string) (PlanCheckResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation {
		return PlanCheckResponse{}, ErrStaleGeneration
	}
	if s.loaded == nil {
		return PlanCheckResponse{}, ErrNoActiveGame
	}
	if !s.isActive() {
		return PlanCheckResponse{}, ErrGameCompleted
	}
	if err := s.rejectIfSandboxFinishedLocked(); err != nil {
		return PlanCheckResponse{}, err
	}
	pos := s.currentPosition()
	if pos == nil {
		return PlanCheckResponse{}, fmt.Errorf("coachsession: no position")
	}
	if !isHumanTurn(pos, s.humanColor) {
		return PlanCheckResponse{}, ErrNotHumanTurn
	}
	note = strings.TrimSpace(note)
	if len(note) > maxPlanNoteLen {
		return PlanCheckResponse{}, fmt.Errorf("coachsession: note exceeds %d characters", maxPlanNoteLen)
	}
	if len(moves) < 1 || len(moves) > 8 {
		return PlanCheckResponse{}, ErrInvalidPlanLength
	}
	moves = cloneSlice(moves)

	if _, _, _, err := s.replayPlanMovesOnCopy(moves); err != nil {
		return PlanCheckResponse{}, err
	}

	planGame, err := s.planGameCopy()
	if err != nil {
		return PlanCheckResponse{}, err
	}
	anchorPly := int64(len(s.history))
	result, err := plancheck.CheckPlan(ctx, s.analysis, planGame, moves, note, engine.DefaultAnalysisNodes)
	if err != nil {
		if errors.Is(err, plancheck.ErrGameAlreadyOver) {
			return PlanCheckResponse{}, ErrPlanGameAlreadyOver
		}
		if errors.Is(err, plancheck.ErrIllegalMove) {
			return PlanCheckResponse{}, ErrIllegalMove
		}
		if errors.Is(err, plancheck.ErrEmptyPlan) || errors.Is(err, plancheck.ErrTooManyPlies) {
			return PlanCheckResponse{}, ErrInvalidPlanLength
		}
		return PlanCheckResponse{}, err
	}

	planID := s.cachePlanResult(generation, anchorPly, note, result)
	if err := s.persistPlanBranch(ctx, planID, anchorPly, note, result); err != nil {
		return PlanCheckResponse{}, err
	}
	if err := s.persistPlanCheckMetric(ctx, anchorPly, note, planID, result); err != nil {
		return PlanCheckResponse{}, err
	}
	return planCheckResponse(planID, anchorPly, result), nil
}

func (s *ChessCoachSession) persistPlanBranch(ctx context.Context, planID string, anchorPly int64, note string, result plancheck.Result) error {
	uciJSON, err := json.Marshal(planMovesUCI(result))
	if err != nil {
		return err
	}
	sanList := make([]string, len(result.Plies))
	for i, p := range result.Plies {
		sanList[i] = p.SAN
	}
	sanJSON, err := json.Marshal(sanList)
	if err != nil {
		return err
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return err
	}
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	var breakPly *int64
	if result.BreakPly != nil {
		v := int64(*result.BreakPly)
		breakPly = &v
	}
	holds := int64(0)
	if result.Holds {
		holds = 1
	}
	row := &coachstore.PlanBranch{
		ID:           planID,
		GameID:       s.loaded.Game.ID,
		BranchID:     branchID,
		PlyIndex:     anchorPly,
		StartFEN:     result.StartFEN,
		MovesUCIJSON: string(uciJSON),
		MovesSANJSON: string(sanJSON),
		Note:         note,
		Holds:        holds,
		BreakPly:     breakPly,
		ResultJSON:   string(resultJSON),
		CreatedAt:    coachstore.NowTimestamp(),
	}
	if err := s.store.SavePlanBranch(ctx, row); err != nil {
		return err
	}
	s.loaded.Plans = append(s.loaded.Plans, *row)
	if err := s.store.EnforceMaxPlansPerGame(ctx, s.loaded.Game.ID, 50); err != nil {
		return err
	}
	plans, err := s.store.ListPlanBranches(ctx, s.loaded.Game.ID, nil)
	if err != nil {
		return err
	}
	s.loaded.Plans = plans
	return nil
}

func (s *ChessCoachSession) planGameCopy() (*chess.Game, error) {
	return buildChessGame(s.gameStartFEN(), s.history)
}

func (s *ChessCoachSession) replayPlanMovesOnCopy(moves []string) (*chess.Game, []string, *LastMove, error) {
	g, err := s.planGameCopy()
	if err != nil {
		return nil, nil, nil, err
	}
	sanList := make([]string, 0, len(moves))
	codec := chess.UCI()
	sanCodec := chess.SAN()
	var last *LastMove
	for i, uci := range moves {
		if planningGameOver(g) {
			return nil, nil, nil, ErrPlanGameAlreadyOver
		}
		pos := g.Position()
		move, err := codec.Decode(pos, uci)
		if err != nil || !pos.IsLegal(move) {
			return nil, nil, nil, ErrIllegalMove
		}
		sanText, _ := sanCodec.Encode(pos, move)
		if _, err := g.MoveText(uci, codec, nil); err != nil {
			return nil, nil, nil, ErrIllegalMove
		}
		applyAutomaticDrawClaimsGame(g)
		from := move.From().String()
		to := move.To().String()
		last = &LastMove{From: from, To: to, UCI: uci, SAN: sanText}
		sanList = append(sanList, sanText)
		if i == len(moves)-1 && planningGameOver(g) {
			// Terminal ply is allowed; extra moves are rejected before the next iteration.
		}
	}
	return g, sanList, last, nil
}

func (s *ChessCoachSession) planLegalFromGame(g *chess.Game, plyCount int, sanList []string, last *LastMove) (PlanLegalResponse, error) {
	pos := g.Position()
	fen := pos.FEN()
	over := planningGameOver(g)
	term := ""
	legal := map[string][]LegalMoveOption{}
	if !over {
		legal = LegalMoveMap(pos)
	} else {
		legal = map[string][]LegalMoveOption{}
		if g.Outcome() != chess.NoOutcome {
			term = terminationFromMethod(g.Method())
		} else if len(pos.LegalMoves()) == 0 {
			if pos.IsCheck() {
				term = "checkmate"
			} else {
				term = "stalemate"
			}
		} else {
			for _, method := range g.EligibleDraws() {
				switch method {
				case chess.ThreefoldRepetition, chess.FivefoldRepetition:
					term = "threefold"
				case chess.FiftyMoveRule, chess.SeventyFiveMoveRule:
					term = "fifty_move"
				case chess.InsufficientMaterial:
					term = "insufficient_material"
				}
				if term != "" {
					break
				}
			}
		}
	}
	checkSquare := ""
	if pos.IsCheck() {
		checkSquare = kingSquare(pos)
	}
	turn := "white"
	if pos.Turn() == chess.Black {
		turn = "black"
	}
	mat, _ := engine.MaterialSnapshot(fen)
	var lastMove *LastMove
	if plyCount > 0 && last != nil {
		lastMove = last
	}
	return PlanLegalResponse{
		FEN:         fen,
		Turn:        turn,
		LastMove:    lastMove,
		CheckSquare: checkSquare,
		LegalMoves:  legal,
		PlyCount:    plyCount,
		SANList:     cloneSlice(sanList),
		IsGameOver:  over,
		Termination: term,
		Material:    materialJSON(mat, s.humanColor == chess.White),
	}, nil
}

func planningGameOver(g *chess.Game) bool {
	if g == nil {
		return false
	}
	if g.Outcome() != chess.NoOutcome {
		return true
	}
	if len(g.Position().LegalMoves()) == 0 {
		return true
	}
	for _, method := range g.EligibleDraws() {
		if method == chess.ThreefoldRepetition || method == chess.FiftyMoveRule {
			return true
		}
	}
	return false
}

func applyAutomaticDrawClaimsGame(g *chess.Game) {
	if g == nil || g.Outcome() != chess.NoOutcome {
		return
	}
	for _, method := range g.EligibleDraws() {
		switch method {
		case chess.ThreefoldRepetition, chess.FiftyMoveRule:
			if err := g.Draw(method); err == nil {
				return
			}
		}
	}
}

type planCheckDetail struct {
	PlanID    string `json:"plan_id"`
	Holds     bool   `json:"holds"`
	BreakPly  *int   `json:"break_ply"`
	BreakKind string `json:"break_kind"`
	MoveCount int    `json:"move_count"`
	Note      string `json:"note"`
	StartFEN  string `json:"start_fen"`
}

func (s *ChessCoachSession) persistPlanCheckMetric(ctx context.Context, anchorPly int64, note, planID string, result plancheck.Result) error {
	detail := planCheckDetail{
		PlanID:    planID,
		Holds:     result.Holds,
		BreakPly:  result.BreakPly,
		BreakKind: result.BreakKind,
		MoveCount: len(result.Plies),
		Note:      note,
		StartFEN:  result.StartFEN,
	}
	var lossCP *int64
	var gradeCode *string
	if result.BreakPly != nil && result.BreakKind == "player_blunder" {
		idx := *result.BreakPly
		if idx >= 0 && idx < len(result.Plies) {
			ply := result.Plies[idx]
			if ply.Side == "player" {
				l := int64(ply.LossCP)
				lossCP = &l
				c := ply.GradeCode
				gradeCode = &c
			}
		}
	}
	body, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	metric := &coachstore.CoachingMetric{
		GameID:     s.loaded.Game.ID,
		BranchID:   branchID,
		Kind:       coachstore.MetricKindPlanCheck,
		Ply:        &anchorPly,
		LossCP:     lossCP,
		GradeCode:  gradeCode,
		DetailJSON: string(body),
		CreatedAt:  coachstore.NowTimestamp(),
	}
	if err := s.store.RecordCoachingMetric(ctx, metric); err != nil {
		return err
	}
	s.metrics = append(s.metrics, *metric)
	return nil
}

func (s *ChessCoachSession) cachePlanResult(generation, anchorPly int64, note string, result plancheck.Result) string {
	if s.planCache == nil {
		s.planCache = make(map[string]cachedPlanCheck)
	}
	id := uuid.NewString()
	s.planCache[id] = cachedPlanCheck{
		Generation: generation,
		AnchorPly:  anchorPly,
		Note:       note,
		Result:     result,
	}
	s.planCacheOrder = append(s.planCacheOrder, id)
	for len(s.planCache) > maxPlanCacheEntries {
		if len(s.planCacheOrder) == 0 {
			break
		}
		oldest := s.planCacheOrder[0]
		s.planCacheOrder = s.planCacheOrder[1:]
		delete(s.planCache, oldest)
	}
	return id
}

func (s *ChessCoachSession) evictStalePlanCache() {
	if len(s.planCache) == 0 {
		return
	}
	gen := s.generation
	for id, e := range s.planCache {
		if e.Generation != gen {
			delete(s.planCache, id)
		}
	}
	filtered := s.planCacheOrder[:0]
	for _, id := range s.planCacheOrder {
		if _, ok := s.planCache[id]; ok {
			filtered = append(filtered, id)
		}
	}
	s.planCacheOrder = filtered
}

func (s *ChessCoachSession) lookupActivePlanAtPly(ctx context.Context, generation, plyIndex int64) (*plancoach.PlanCoachFacts, error) {
	var cached *cachedPlanCheck
	for _, id := range s.planCacheOrder {
		entry, ok := s.planCache[id]
		if !ok {
			continue
		}
		if entry.Generation == generation && entry.AnchorPly == plyIndex {
			dup := entry
			cached = &dup
		}
	}
	if cached != nil {
		if cached.CoachFacts != nil {
			facts := *cached.CoachFacts
			return &facts, nil
		}
		facts, err := plancoach.BuildPlanCoachFacts(ctx, s.analysis, cached.Result, planMovesUCI(cached.Result))
		if err != nil {
			return nil, err
		}
		return &facts, nil
	}
	branchID := chatBranchID(s.loaded.Game.ActiveBranchID)
	var best *coachstore.PlanBranch
	for i := range s.loaded.Plans {
		p := &s.loaded.Plans[i]
		if p.BranchID != branchID || p.PlyIndex != plyIndex {
			continue
		}
		if best == nil || p.CreatedAt > best.CreatedAt || (p.CreatedAt == best.CreatedAt && p.ID > best.ID) {
			best = p
		}
	}
	if best == nil {
		return nil, nil
	}
	var result plancheck.Result
	if err := json.Unmarshal([]byte(best.ResultJSON), &result); err != nil {
		return nil, fmt.Errorf("coachsession: plan result json: %w", err)
	}
	facts, err := plancoach.BuildPlanCoachFacts(ctx, s.analysis, result, planMovesUCI(result))
	if err != nil {
		return nil, err
	}
	return &facts, nil
}

func planCheckResponse(planID string, anchorPly int64, result plancheck.Result) PlanCheckResponse {
	var breakKind *string
	if result.BreakKind != "" {
		k := result.BreakKind
		breakKind = &k
	}
	return PlanCheckResponse{
		PlanID:            planID,
		AnchorPly:         anchorPly,
		StartFEN:          result.StartFEN,
		HumanColor:        result.HumanColor,
		Note:              result.Note,
		Holds:             result.Holds,
		BreakPly:          result.BreakPly,
		BreakKind:         breakKind,
		OpponentHadBetter: result.OpponentHadBetter,
		Summary:           result.Summary,
		Plies:             cloneSlice(result.Plies),
		MoveVerdicts:      cloneSlice(result.MoveVerdicts),
		ShowMe:            result.ShowMe,
	}
}
