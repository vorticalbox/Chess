package plancoach

import (
	"context"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// BuildPlanCoachFacts derives coaching facts from a cached plan check and the
// submitted plan moves. Best-move analysis uses TopMoves at the FEN before the
// breaking player decision (or the anchor for opponent-break lines).
func BuildPlanCoachFacts(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	result plancheck.Result,
	planMovesUCI []string,
) (PlanCoachFacts, error) {
	if analysis == nil {
		return PlanCoachFacts{}, fmt.Errorf("plancoach: analysis engine required")
	}
	if len(planMovesUCI) == 0 {
		return PlanCoachFacts{}, fmt.Errorf("plancoach: plan moves required")
	}

	facts := PlanCoachFacts{
		Result:       result,
		PlanMovesUCI: append([]string(nil), planMovesUCI...),
		Holds:        result.Holds,
		BreakKind:    result.BreakKind,
		Note:         result.Note,
	}

	pos, err := chess.ParseFEN(result.StartFEN)
	if err != nil {
		return PlanCoachFacts{}, err
	}
	codec := chess.UCI()
	facts.PlanFENs = []string{pos.FEN()}

	for _, uci := range planMovesUCI {
		move, err := codec.Decode(pos, uci)
		if err != nil {
			return PlanCoachFacts{}, fmt.Errorf("plancoach: decode %s: %w", uci, err)
		}
		pos = pos.Update(move)
		facts.PlanFENs = append(facts.PlanFENs, pos.FEN())
	}

	breakIdx := -1
	if result.BreakPly != nil {
		breakIdx = *result.BreakPly
		facts.BreakPly = breakIdx
	}
	if breakIdx >= 0 && breakIdx < len(result.Plies) {
		ply := result.Plies[breakIdx]
		facts.BreakPlayerSAN = ply.SAN
		facts.BreakPlayerUCI = ply.UCI
		if ply.Side == "player" {
			facts.TroubleFrom, facts.TroubleTo = moveEndpoints(posBeforeMove(facts.PlanFENs, breakIdx), ply.UCI)
			facts.TroublePiece = pieceTypeAtSquare(posBeforeMove(facts.PlanFENs, breakIdx), facts.TroubleFrom)
			facts.Punishing = ply.PunishingFacts
			facts.ConsequenceClass = consequenceFromPunish(ply.PunishingFacts, ply.RefutationSAN != "")
		} else {
			facts.MissedOpponentReply = ply.BestReplySAN
			if facts.MissedOpponentReply == "" {
				facts.MissedOpponentReply = ply.RefutationSAN
			}
			facts.ConsequenceClass = ConsequenceStrongerReply
			if breakIdx > 0 {
				prev := result.Plies[breakIdx-1]
				facts.BreakPlayerSAN = prev.SAN
				facts.BreakPlayerUCI = prev.UCI
				facts.TroubleFrom, facts.TroubleTo = moveEndpoints(posBeforeMove(facts.PlanFENs, breakIdx-1), prev.UCI)
				facts.TroublePiece = pieceTypeAtSquare(posBeforeMove(facts.PlanFENs, breakIdx-1), facts.TroubleFrom)
			}
		}
	} else if result.Holds {
		facts.ConsequenceClass = ConsequencePlanHolds
	}

	facts.CreditPlies = collectCredit(result, breakIdx)

	anchorFEN := bestMoveAnchorFEN(facts, breakIdx)
	if anchorFEN != "" {
		if err := fillBestMove(ctx, analysis, anchorFEN, &facts); err != nil {
			return PlanCoachFacts{}, err
		}
	}

	return facts, nil
}

func posBeforeMove(fens []string, plyIndex int) *chess.Position {
	if plyIndex < 0 || plyIndex >= len(fens) {
		return nil
	}
	pos, _ := chess.ParseFEN(fens[plyIndex])
	return pos
}

func moveEndpoints(pos *chess.Position, uci string) (from, to string) {
	if pos == nil || uci == "" {
		return "", ""
	}
	move, err := chess.UCI().Decode(pos, uci)
	if err != nil {
		return "", ""
	}
	return move.From().String(), move.To().String()
}

func pieceTypeAtSquare(pos *chess.Position, sq string) string {
	if pos == nil || sq == "" {
		return ""
	}
	square := parseSquareName(sq)
	if square == chess.NoSquare {
		return ""
	}
	return pieceNameSymbol(pos.Board().Piece(square))
}

func pieceNameSymbol(p chess.Piece) string {
	switch p.Type() {
	case chess.Queen:
		return "queen"
	case chess.Rook:
		return "rook"
	case chess.Bishop:
		return "bishop"
	case chess.Knight:
		return "knight"
	case chess.Pawn:
		return "pawn"
	case chess.King:
		return "king"
	default:
		return "piece"
	}
}

func parseSquareName(s string) chess.Square {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) != 2 {
		return chess.NoSquare
	}
	file := s[0] - 'a'
	rank := s[1] - '1'
	if file > 7 || rank > 7 {
		return chess.NoSquare
	}
	return chess.Square(int(file) + int(rank)*8)
}

func consequenceFromPunish(pf *plancheck.PunishingFacts, hasRefutation bool) ConsequenceClass {
	if pf != nil {
		if pf.IsCapture {
			return ConsequenceCapture
		}
		if pf.GivesCheck {
			return ConsequenceCheck
		}
	}
	if hasRefutation {
		return ConsequenceStrongerReply
	}
	return ConsequenceStrongerReply
}

func collectCredit(result plancheck.Result, breakIdx int) []CreditPly {
	limit := len(result.Plies)
	if breakIdx >= 0 {
		limit = breakIdx
	}
	out := make([]CreditPly, 0, limit)
	for i := 0; i < limit; i++ {
		ply := result.Plies[i]
		if ply.Side != "player" {
			continue
		}
		switch ply.GradeCode {
		case "best", "excellent", "good":
			out = append(out, CreditPly{SAN: ply.SAN, GradeCode: ply.GradeCode})
		}
	}
	return out
}

func bestMoveAnchorFEN(facts PlanCoachFacts, breakIdx int) string {
	if len(facts.PlanFENs) == 0 {
		return ""
	}
	if facts.Holds {
		return facts.PlanFENs[0]
	}
	if breakIdx < 0 {
		return facts.PlanFENs[0]
	}
	ply := facts.Result.Plies[breakIdx]
	if ply.Side == "player" {
		if breakIdx < len(facts.PlanFENs) {
			return facts.PlanFENs[breakIdx]
		}
		return ""
	}
	// hopeful_opponent_move: first player ply after break in the plan, else anchor at break.
	for i := breakIdx + 1; i < len(facts.Result.Plies); i++ {
		if facts.Result.Plies[i].Side == "player" && i < len(facts.PlanFENs) {
			return facts.PlanFENs[i]
		}
	}
	if breakIdx < len(facts.PlanFENs) {
		return facts.PlanFENs[breakIdx]
	}
	return facts.PlanFENs[0]
}

// PlanFactsForVisualFilter returns facts for Socratic UI tool stripping at liveFEN.
// When allowAnswer is false, BestSAN/UCI/Origin/Dest come from analysis at liveFEN
// so later plan-break bests cannot leak on the current board. Other plan fields are kept.
func PlanFactsForVisualFilter(
	ctx context.Context,
	analysis engine.AnalysisEngine,
	liveFEN string,
	allowAnswer bool,
	plan *PlanCoachFacts,
) (*PlanCoachFacts, error) {
	if allowAnswer {
		return plan, nil
	}
	liveFEN = strings.TrimSpace(liveFEN)
	if analysis == nil || liveFEN == "" {
		return plan, nil
	}
	if plan != nil {
		anchor := bestMoveAnchorFEN(*plan, plan.BreakPly)
		if anchor != "" && liveFEN == anchor {
			return plan, nil
		}
	}
	liveBest, err := BuildLiveBestMoveFacts(ctx, analysis, liveFEN)
	if err != nil {
		return nil, err
	}
	if liveBest.BestSAN == "" && liveBest.BestUCI == "" {
		return plan, nil
	}
	if plan == nil {
		return &liveBest, nil
	}
	merged := *plan
	merged.BestSAN = liveBest.BestSAN
	merged.BestUCI = liveBest.BestUCI
	merged.BestOrigin = liveBest.BestOrigin
	merged.BestDest = liveBest.BestDest
	merged.BestPiece = liveBest.BestPiece
	merged.BestIsCapture = liveBest.BestIsCapture
	merged.BestCapturedPiece = liveBest.BestCapturedPiece
	merged.BestPV = liveBest.BestPV
	return &merged, nil
}

// BuildLiveBestMoveFacts fills only engine best-move fields at the live FEN.
// Use for Socratic visual verification when no checked plan exists; omit from
// LLM prompts when allowAnswer is false.
func BuildLiveBestMoveFacts(ctx context.Context, analysis engine.AnalysisEngine, fen string) (PlanCoachFacts, error) {
	if analysis == nil {
		return PlanCoachFacts{}, fmt.Errorf("plancoach: analysis engine required")
	}
	fen = strings.TrimSpace(fen)
	if fen == "" {
		return PlanCoachFacts{}, fmt.Errorf("plancoach: fen required")
	}
	facts := PlanCoachFacts{}
	if err := fillBestMove(ctx, analysis, fen, &facts); err != nil {
		return PlanCoachFacts{}, err
	}
	return facts, nil
}

func fillBestMove(ctx context.Context, analysis engine.AnalysisEngine, fen string, facts *PlanCoachFacts) error {
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return err
	}
	lines, err := analysis.TopMoves(ctx, pos, 1, engine.DefaultAnalysisNodes)
	if err != nil {
		return err
	}
	if len(lines) == 0 || len(lines[0].PV) == 0 {
		return nil
	}
	pv := lines[0].PV[0]
	move, err := chess.UCI().Decode(pos, pv)
	if err != nil {
		return nil
	}
	facts.BestUCI = pv
	facts.BestOrigin = move.From().String()
	facts.BestDest = move.To().String()
	facts.BestPiece = pieceNameSymbol(pos.Board().Piece(move.From()))
	facts.BestIsCapture = pos.Board().Piece(move.To()) != chess.NoPiece && pos.Board().Piece(move.To()).Color() != pos.Turn()
	if facts.BestIsCapture {
		facts.BestCapturedPiece = pieceNameSymbol(pos.Board().Piece(move.To()))
	}
	san, err := chess.SAN().Encode(pos, move)
	if err == nil {
		facts.BestSAN = san
	}
	facts.BestPV = lines[0].SAN
	if len(facts.BestPV) > 5 {
		facts.BestPV = facts.BestPV[:5]
	}
	return nil
}