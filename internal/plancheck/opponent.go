package plancheck

import (
	"context"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
)

func classifyOpponentMove(best, played engine.EngineLine, sameMove bool) string {
	grade := engine.ClassifyMove(best.Score, played.Score, sameMove)
	if sameMove || grade.LossCP < 20 {
		return "best"
	}
	if grade.LossCP < 110 && !missedMateClass(grade.Code) {
		return "reasonable"
	}
	return "mistake"
}

func missedMateClass(code string) bool {
	return code == "blunder"
}

func assessPlanVsBest(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	pos *chess.Position,
	human chess.Color,
	planMoves []string,
	opponentPlyIndex int,
	bestReplyUCI string,
	nodes int,
) (string, error) {
	if bestReplyUCI == "" {
		return "holds", nil
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		return "", err
	}
	codec := chess.UCI()
	bestMove, err := codec.Decode(clone, bestReplyUCI)
	if err != nil {
		return "", err
	}
	if !clone.IsLegal(bestMove) {
		return "fails", nil
	}
	clone = clone.Update(bestMove)

	for j := opponentPlyIndex + 1; j < len(planMoves); j++ {
		move, err := codec.Decode(clone, planMoves[j])
		if err != nil || !clone.IsLegal(move) {
			if j%2 == 0 {
				return "illegal_followup", nil
			}
			return "fails", nil
		}
		if j%2 == 0 {
			best, played, _, err := evaluateSingleMove(ctx, analysis, clone, move, nodes)
			if err != nil {
				return "", err
			}
			same := len(best.PV) > 0 && len(played.PV) > 0 && best.PV[0] == played.PV[0]
			grade := engine.ClassifyMove(best.Score, played.Score, same)
			if grade.Code == "mistake" || grade.Code == "blunder" {
				return "fails", nil
			}
		}
		clone = clone.Update(move)
	}
	_ = human
	return "holds", nil
}

func evaluateSingleMove(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	pos *chess.Position,
	move chess.Move,
	nodes int,
) (best engine.EngineLine, played engine.EngineLine, sameMove bool, err error) {
	lines, err := analysis.TopMoves(ctx, pos, 1, nodes)
	if err != nil {
		return engine.EngineLine{}, engine.EngineLine{}, false, err
	}
	if len(lines) == 0 {
		return engine.EngineLine{}, engine.EngineLine{}, false, ErrIllegalMove
	}
	best = lines[0]
	played, err = analysis.EvaluateMove(ctx, pos, &move, nodes)
	if err != nil {
		return engine.EngineLine{}, engine.EngineLine{}, false, err
	}
	sameMove = len(best.PV) > 0 && len(played.PV) > 0 && best.PV[0] == played.PV[0]
	if sameMove {
		played = best
	}
	return best, played, sameMove, nil
}
