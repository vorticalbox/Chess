package engine

import "github.com/corentings/chess/v3"

// mateScoreBase is the centipawn magnitude used when converting mate scores
// into a comparable LossCP scale. Mate-in-N maps to ±(mateScoreBase - N).
const mateScoreBase = 100000

// CPScore packs a centipawn evaluation.
func CPScore(cp int) PackedScore {
	v := cp
	return PackedScore{CP: &v}
}

// MateScore packs a signed mate-in-N evaluation. Positive means the scored
// side mates.
func MateScore(mate int) PackedScore {
	v := mate
	return PackedScore{Mate: &v}
}

// PackScore builds a PackedScore from optional UCI cp and mate values.
// Mate wins when both are set. Pointers are copied so callers may reuse them.
func PackScore(cp *int, mate *int) PackedScore {
	if mate != nil {
		return MateScore(*mate)
	}
	if cp != nil {
		return CPScore(*cp)
	}
	return CPScore(0)
}

// WhitePOV converts a side-to-move PackedScore into a White-POV score.
func WhitePOV(score PackedScore, turn chess.Color) PackedScore {
	if turn != chess.Black {
		return cloneScore(score)
	}
	if score.Mate != nil {
		return MateScore(-*score.Mate)
	}
	if score.CP != nil {
		return CPScore(-*score.CP)
	}
	return CPScore(0)
}

// EvalDelta returns best minus played in centipawns from the scored side's
// perspective. Mate scores are mapped onto the mateScoreBase scale. The
// result may be negative when the played score is better than best.
func EvalDelta(best, played PackedScore) int {
	return scoreToCP(best) - scoreToCP(played)
}

// ClassifyMove grades a played move against the best score. Scores are from
// the side to move. LossCP is clamped to >= 0. sameMove or LossCP == 0 is
// best; missed or allowed decisive mates are blunders.
func ClassifyMove(bestScore, playedScore PackedScore, sameMove bool) MoveGrade {
	loss := EvalDelta(bestScore, playedScore)
	if loss < 0 {
		loss = 0
	}

	code := "blunder"
	switch {
	case sameMove || loss == 0:
		code = "best"
		loss = 0
	case missedOrAllowedMate(bestScore, playedScore):
		code = "blunder"
	case loss < 20:
		code = "excellent"
	case loss < 55:
		code = "good"
	case loss < 110:
		code = "inaccuracy"
	case loss < 220:
		code = "mistake"
	}

	return MoveGrade{
		Code:   code,
		Label:  gradeLabel(code),
		LossCP: loss,
	}
}

func missedOrAllowedMate(best, played PackedScore) bool {
	bestMateForUs := best.Mate != nil && *best.Mate > 0
	playedMateForUs := played.Mate != nil && *played.Mate > 0
	playedMateAgainstUs := played.Mate != nil && *played.Mate <= 0
	bestMateAgainstUs := best.Mate != nil && *best.Mate <= 0

	missed := bestMateForUs && !playedMateForUs
	allowed := playedMateAgainstUs && !bestMateAgainstUs
	return missed || allowed
}

func scoreToCP(score PackedScore) int {
	if score.Mate != nil {
		n := *score.Mate
		switch {
		case n > 0:
			return mateScoreBase - n
		case n < 0:
			return -mateScoreBase - n
		default:
			return -mateScoreBase
		}
	}
	if score.CP != nil {
		return *score.CP
	}
	return 0
}

func cloneScore(score PackedScore) PackedScore {
	if score.Mate != nil {
		return MateScore(*score.Mate)
	}
	if score.CP != nil {
		return CPScore(*score.CP)
	}
	return PackedScore{}
}

func gradeLabel(code string) string {
	switch code {
	case "best":
		return "Best"
	case "excellent":
		return "Excellent"
	case "good":
		return "Good"
	case "inaccuracy":
		return "Inaccuracy"
	case "mistake":
		return "Mistake"
	case "blunder":
		return "Blunder"
	default:
		return code
	}
}
