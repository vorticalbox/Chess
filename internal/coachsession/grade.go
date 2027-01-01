package coachsession

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
)

type gradeDetail struct {
	FENBefore    string `json:"fen_before"`
	EvalBeforeCP int    `json:"eval_before_cp"`
	PlayedSAN    string `json:"played_san"`
	PlayedUCI    string `json:"played_uci"`
}

func (s *ChessCoachSession) gradeHumanMove(ctx context.Context, before *chess.Position, move *chess.Move, uci string) (engine.MoveGrade, gradeDetail, error) {
	clone := before
	top, err := s.analysis.TopMoves(ctx, clone, 1, engine.DefaultAnalysisNodes)
	if err != nil {
		return engine.MoveGrade{}, gradeDetail{}, err
	}
	playedLine, err := s.analysis.EvaluateMove(ctx, clone, move, engine.DefaultAnalysisNodes)
	if err != nil {
		return engine.MoveGrade{}, gradeDetail{}, err
	}
	var bestLine engine.EngineLine
	if len(top) > 0 {
		bestLine = top[0]
	}
	sameMove := len(bestLine.PV) > 0 && bestLine.PV[0] == uci
	grade := engine.ClassifyMove(bestLine.Score, playedLine.Score, sameMove)
	sanText, _ := chess.SAN().Encode(clone, *move)
	evalBefore := 0
	if bestLine.ScoreWhite.CP != nil {
		evalBefore = *bestLine.ScoreWhite.CP
	}
	detail := gradeDetail{
		FENBefore:    clone.FEN(),
		EvalBeforeCP: evalBefore,
		PlayedSAN:    sanText,
		PlayedUCI:    uci,
	}
	return grade, detail, nil
}

func (s *ChessCoachSession) persistGradeMetric(ctx context.Context, ply int64, grade engine.MoveGrade, detail gradeDetail) error {
	body, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	code := grade.Code
	loss := int64(grade.LossCP)
	branchID := s.loaded.Game.ActiveBranchID
	if branchID == "" {
		branchID = coachstore.MainBranchID
	}
	metric := &coachstore.CoachingMetric{
		GameID:     s.loaded.Game.ID,
		BranchID:   branchID,
		Kind:       coachstore.MetricKindMoveGrade,
		Ply:        &ply,
		LossCP:     &loss,
		GradeCode:  &code,
		DetailJSON: string(body),
		CreatedAt:  coachstore.NowTimestamp(),
	}
	if err := s.store.RecordCoachingMetric(ctx, metric); err != nil {
		return err
	}
	s.metrics = append(s.metrics, *metric)
	return nil
}

func metricBranchID(m coachstore.CoachingMetric) string {
	if m.BranchID == "" {
		return coachstore.MainBranchID
	}
	return m.BranchID
}

func (s *ChessCoachSession) coachCardBranchAtPly(ply int64) string {
	forkPly := s.activeForkPly()
	onFork := !s.onMainlineBranch()
	activeID := s.loaded.Game.ActiveBranchID
	if activeID == "" {
		activeID = coachstore.MainBranchID
	}
	return s.historyFrameBranchID(int(ply), forkPly, onFork, activeID)
}

func metricDetailAtPly(metrics []coachstore.CoachingMetric, ply int64, branchID string) (gradeDetail, engine.MoveGrade, bool) {
	if branchID == "" {
		branchID = coachstore.MainBranchID
	}
	for i := len(metrics) - 1; i >= 0; i-- {
		m := metrics[i]
		if m.Kind != coachstore.MetricKindMoveGrade || m.Ply == nil || *m.Ply != ply {
			continue
		}
		if metricBranchID(m) != branchID {
			continue
		}
		var detail gradeDetail
		if err := json.Unmarshal([]byte(m.DetailJSON), &detail); err != nil {
			return gradeDetail{}, engine.MoveGrade{}, false
		}
		grade := engine.MoveGrade{Code: "good"}
		if m.GradeCode != nil {
			grade.Code = *m.GradeCode
			grade.Label = *m.GradeCode
		}
		if m.LossCP != nil {
			grade.LossCP = int(*m.LossCP)
		}
		return detail, grade, true
	}
	return gradeDetail{}, engine.MoveGrade{}, false
}

func evalBeforeCPFromTop(ctx context.Context, analysis engine.AnalysisEngine, pos *chess.Position) (int, error) {
	ev, err := analysis.EvaluateBoard(ctx, pos, engine.DefaultAnalysisNodes)
	if err != nil {
		return 0, err
	}
	if ev.Score.CP != nil {
		return *ev.Score.CP, nil
	}
	if ev.Score.Mate != nil {
		return 0, nil
	}
	return 0, nil
}

func bestSANForCoach(ctx context.Context, analysis engine.AnalysisEngine, before *chess.Position) string {
	top, err := analysis.TopMoves(ctx, before, 1, engine.DefaultAnalysisNodes)
	if err != nil || len(top) == 0 || len(top[0].SAN) == 0 {
		return ""
	}
	return top[0].SAN[0]
}

func gradeAllowsBestMove(code string) bool {
	switch code {
	case "mistake", "blunder", "inaccuracy":
		return true
	default:
		return false
	}
}

func playedMoveFromHistory(history []string, ply int64) (string, error) {
	idx := int(ply) - 1
	if idx < 0 || idx >= len(history) {
		return "", fmt.Errorf("ply %d out of range", ply)
	}
	return history[idx], nil
}