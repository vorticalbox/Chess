package plancheck

import (
	"context"
	"fmt"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
)

// CheckPlan evaluates a 1–8 ply human-first plan on a board copy.
func CheckPlan(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	boardCopy *chess.Game,
	uciMoves []string,
	note string,
	nodes int,
) (Result, error) {
	if len(uciMoves) == 0 {
		return Result{}, ErrEmptyPlan
	}
	if len(uciMoves) > 8 {
		return Result{}, ErrTooManyPlies
	}
	if analysis == nil || boardCopy == nil {
		return Result{}, fmt.Errorf("analysis engine and board copy are required")
	}
	if nodes <= 0 {
		nodes = engine.DefaultAnalysisNodes
	}

	human := boardCopy.Position().Turn()
	anchorGame, err := cloneGame(boardCopy)
	if err != nil {
		return Result{}, err
	}
	walkGame, err := cloneGame(boardCopy)
	if err != nil {
		return Result{}, err
	}
	startFEN := walkGame.Position().FEN()

	result := Result{
		StartFEN:   startFEN,
		HumanColor: humanColorString(human),
		Note:       note,
		Holds:      true,
		Plies:      make([]PlyResult, 0, len(uciMoves)),
	}

	var breakPly *int
	breakKind := ""
	opponentHadBetter := false
	codec := chess.UCI()

	for i, uci := range uciMoves {
		if planGameOver(walkGame) {
			return Result{}, ErrGameAlreadyOver
		}
		pos := walkGame.Position()
		move, err := codec.Decode(pos, uci)
		if err != nil || !pos.IsLegal(move) {
			return Result{}, fmt.Errorf("%w: %s", ErrIllegalMove, uci)
		}
		san, _ := chess.SAN().Encode(pos, move)

		ply := PlyResult{
			PlyIndex:          i,
			UCI:               uci,
			SAN:               san,
			RefutationLineSAN: []string{},
			BestReplyLineSAN:  []string{},
			RefutationFrames:  []ReplayFrameJSON{},
			BestReplyFrames:   []ReplayFrameJSON{},
		}

		isPlayer := i%2 == 0
		if isPlayer {
			ply.Side = "player"
			if err := evaluatePlayerPly(ctx, analysis, pos, move, &ply, human, anchorGame, uciMoves, nodes); err != nil {
				return Result{}, err
			}
			if ply.GradeCode == "mistake" || ply.GradeCode == "blunder" {
				if breakPly == nil {
					breakPly = &i
					breakKind = "player_blunder"
					result.Holds = false
				}
			}
		} else {
			ply.Side = "opponent"
			if err := evaluateOpponentPly(ctx, analysis, pos, move, &ply, human, uciMoves, nodes); err != nil {
				return Result{}, err
			}
			if ply.OppClass != "best" && ply.OppClass != "forced" {
				if ply.PlanVsBest == "holds" {
					opponentHadBetter = true
				} else if ply.OppClass == "mistake" && ply.PlanVsBest != "holds" && breakPly == nil {
					breakPly = &i
					breakKind = "hopeful_opponent_move"
					result.Holds = false
				}
			}
		}

		result.Plies = append(result.Plies, ply)

		if _, err := walkGame.MoveText(uci, codec, nil); err != nil {
			return Result{}, fmt.Errorf("%w: %s", ErrIllegalMove, uci)
		}
	}

	result.BreakPly = breakPly
	result.BreakKind = breakKind
	if breakPly != nil {
		result.Holds = false
	} else {
		result.Holds = true
	}
	result.OpponentHadBetter = opponentHadBetter && result.Holds

	buildShowMe(&result, startFEN, uciMoves)
	moveVerdicts, summary := RenderPlanTemplates(result)
	result.MoveVerdicts = moveVerdicts
	result.Summary = summary

	return result, nil
}

func evaluatePlayerPly(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	pos *chess.Position,
	move chess.Move,
	ply *PlyResult,
	human chess.Color,
	anchor *chess.Game,
	planMoves []string,
	nodes int,
) error {
	best, played, sameMove, err := evaluateSingleMove(ctx, analysis, pos, move, nodes)
	if err != nil {
		return err
	}
	grade := engine.ClassifyMove(best.Score, played.Score, sameMove)
	ply.GradeCode = grade.Code
	ply.GradeLabel = grade.Label
	ply.LossCP = grade.LossCP

	afterPlayer := pos.Update(move)
	if !meaningfulLoss(grade) {
		return nil
	}

	var refutationPV []string
	if reply, err := analysis.TopMoves(ctx, afterPlayer, 1, nodes); err == nil && len(reply) > 0 && len(reply[0].PV) > 0 {
		refutationPV = reply[0].PV
	} else {
		refutationPV = refutationFromPlayed(played.PV)
	}
	if len(refutationPV) == 0 {
		return nil
	}
	ply.RefutationUCI = refutationPV[0]
	ply.RefutationSAN, _ = chess.SAN().Encode(afterPlayer, mustDecode(afterPlayer, refutationPV[0]))

	lineSAN := sanLineFromPV(afterPlayer, refutationPV)
	if len(lineSAN) > 5 {
		lineSAN = lineSAN[:5]
	}
	ply.RefutationLineSAN = lineSAN

	frames, err := engine.LineFrames(afterPlayer, refutationPV)
	if err == nil {
		ply.RefutationFrames = FramesToJSON(frames)
	}

	netMat, err := netMaterialFromPV(afterPlayer, human, refutationPV)
	if err == nil {
		ply.NetMaterialChange = netMat
	}

	fromSq := mustDecode(afterPlayer, refutationPV[0]).From().String()
	facts, err := punishingFacts(afterPlayer, refutationPV[0], wasLastToMovePtr(anchor, planMoves, ply.PlyIndex, fromSq))
	if err == nil {
		ply.PunishingFacts = facts
	}
	return nil
}

func evaluateOpponentPly(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	pos *chess.Position,
	move chess.Move,
	ply *PlyResult,
	human chess.Color,
	planMoves []string,
	nodes int,
) error {
	legal := pos.LegalMoves()
	if len(legal) == 1 {
		ply.OppClass = "forced"
		return nil
	}

	best, played, sameMove, err := evaluateSingleMove(ctx, analysis, pos, move, nodes)
	if err != nil {
		return err
	}
	ply.OppClass = classifyOpponentMove(best, played, sameMove)

	if ply.OppClass == "best" || ply.OppClass == "forced" {
		return nil
	}

	if len(best.PV) == 0 {
		return nil
	}
	ply.BestReplyUCI = best.PV[0]
	ply.BestReplySAN, _ = chess.SAN().Encode(pos, mustDecode(pos, best.PV[0]))

	replyLine := best.PV
	lineSAN := sanLineFromPV(pos, replyLine)
	if len(lineSAN) > 5 {
		lineSAN = lineSAN[:5]
	}
	ply.BestReplyLineSAN = lineSAN

	frames, err := engine.LineFrames(pos, replyLine)
	if err == nil {
		ply.BestReplyFrames = FramesToJSON(frames)
	}

	planVsBest, err := assessPlanVsBest(ctx, analysis, pos, human, planMoves, ply.PlyIndex, ply.BestReplyUCI, nodes)
	if err != nil {
		return err
	}
	ply.PlanVsBest = planVsBest
	return nil
}

func meaningfulLoss(grade engine.MoveGrade) bool {
	return grade.LossCP >= 55 || grade.Code == "blunder"
}

func refutationFromPlayed(pv []string) []string {
	if len(pv) <= 1 {
		return nil
	}
	return pv[1:]
}

func sanLineFromPV(pos *chess.Position, pv []string) []string {
	if len(pv) == 0 {
		return []string{}
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		return []string{}
	}
	codec := chess.UCI()
	sanCodec := chess.SAN()
	out := make([]string, 0, len(pv))
	for _, uci := range pv {
		move, err := codec.Decode(clone, uci)
		if err != nil {
			break
		}
		s, _ := sanCodec.Encode(clone, move)
		out = append(out, s)
		clone = clone.Update(move)
	}
	return out
}

func mustDecode(pos *chess.Position, uci string) chess.Move {
	move, err := chess.UCI().Decode(pos, uci)
	if err != nil {
		return chess.Move{}
	}
	return move
}

func buildShowMe(result *Result, startFEN string, uciMoves []string) {
	planEnd := len(uciMoves)
	if result.BreakPly != nil {
		planEnd = *result.BreakPly + 1
	}
	planSlice := uciMoves[:planEnd]
	anchor, _ := chess.ParseFEN(startFEN)
	planFrames, _ := engine.LineFrames(anchor, planSlice)
	result.ShowMe.PlanFrames = FramesToJSON(planFrames)
	result.ShowMe.RefutationFrames = []ReplayFrameJSON{}

	if result.BreakPly == nil {
		return
	}
	idx := *result.BreakPly
	if idx < 0 || idx >= len(result.Plies) {
		return
	}
	ply := result.Plies[idx]
	switch result.BreakKind {
	case "player_blunder":
		result.ShowMe.RefutationFrames = cloneJSONSlice(ply.RefutationFrames)
	case "hopeful_opponent_move":
		result.ShowMe.RefutationFrames = cloneJSONSlice(ply.BestReplyFrames)
	}
}

func cloneJSONSlice(in []ReplayFrameJSON) []ReplayFrameJSON {
	if len(in) == 0 {
		return []ReplayFrameJSON{}
	}
	out := make([]ReplayFrameJSON, len(in))
	copy(out, in)
	return out
}
