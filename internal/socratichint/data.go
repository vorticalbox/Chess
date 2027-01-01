package socratichint

import (
	"context"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/engine"
)

// ComputeSocraticHintData collects MultiPV-3 lines plus threat facts.
func ComputeSocraticHintData(ctx context.Context, analysis engine.AnalysisEngine, pos *chess.Position, moveHistory []string, nodes int) (HintData, error) {
	return computeSocraticHintData(ctx, analysis, "", pos, moveHistory, nodes)
}

// ComputeSocraticHintDataWithStart is like ComputeSocraticHintData when the
// caller knows the branch start FEN explicitly.
func ComputeSocraticHintDataWithStart(ctx context.Context, analysis engine.AnalysisEngine, startFEN string, pos *chess.Position, moveHistory []string, nodes int) (HintData, error) {
	return computeSocraticHintData(ctx, analysis, startFEN, pos, moveHistory, nodes)
}

func computeSocraticHintData(ctx context.Context, analysis engine.AnalysisEngine, startFEN string, pos *chess.Position, moveHistory []string, nodes int) (HintData, error) {
	if pos == nil {
		return HintData{}, errNilPosition
	}
	if analysis == nil {
		return HintData{}, errNilAnalysis
	}
	if nodes <= 0 {
		nodes = hintAnalysisNodes
	}

	lines, err := analysis.TopMoves(ctx, pos, 3, nodes)
	if err != nil {
		return HintData{}, err
	}
	threats, err := extractThreatFacts(ctx, analysis, startFEN, pos, moveHistory)
	if err != nil {
		return HintData{}, err
	}

	candidates, err := buildCandidates(pos, lines)
	if err != nil {
		return HintData{}, err
	}
	data := HintData{
		FEN:          pos.FEN(),
		Turn:         pos.Turn(),
		InCheck:      pos.IsCheck(),
		Candidates:   candidates,
		Threats:      threats,
		DestSquares:  map[string]struct{}{},
		MovedPieces:  map[string]struct{}{},
		SANBlocked:   map[string]struct{}{},
		UCIBlocked:   map[string]struct{}{},
	}
	for _, c := range candidates {
		data.DestSquares[c.DestSquare] = struct{}{}
		data.MovedPieces[c.PieceName] = struct{}{}
		for _, san := range c.SANVariants {
			data.SANBlocked[san] = struct{}{}
		}
		data.UCIBlocked[c.UCI] = struct{}{}
	}

	data.SoleGoodMove, data.SharedIdea = classifyTopMoves(candidates)
	data.InRealDanger = computeInRealDanger(ctx, analysis, pos, threats, nodes)
	return data, nil
}

func buildCandidates(pos *chess.Position, lines []engine.EngineLine) ([]HintCandidate, error) {
	codec := chess.UCI()
	sanCodec := chess.SAN()
	out := make([]HintCandidate, 0, len(lines))
	for _, line := range lines {
		if len(line.PV) == 0 {
			continue
		}
		move, err := codec.Decode(pos, line.PV[0])
		if err != nil {
			return nil, err
		}
		san, err := sanCodec.Encode(pos, move)
		if err != nil {
			return nil, err
		}
		variants := sanVariants(san)
		uci, err := codec.Encode(pos, move)
		if err != nil {
			return nil, err
		}
		piece := pos.Board().Piece(move.From())
		out = append(out, HintCandidate{
			SANVariants: variants,
			UCI:         uci,
			DestSquare:  move.To().String(),
			Origin:      move.From().String(),
			PieceName:   pieceName(piece.Type()),
			Line:        line,
		})
	}
	return out, nil
}

func sanVariants(san string) []string {
	set := map[string]struct{}{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		set[s] = struct{}{}
		set[trimSANMates(s)] = struct{}{}
	}
	add(san)
	base := trimSANMates(san)
	add(base + "+")
	add(base + "#")
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	return out
}

func trimSANMates(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '+' || s[len(s)-1] == '#') {
		s = s[:len(s)-1]
	}
	return s
}

func classifyTopMoves(candidates []HintCandidate) (sole bool, shared string) {
	if len(candidates) == 0 {
		return false, ""
	}
	if len(candidates) == 1 {
		return true, "single"
	}
	best := scoreCP(candidates[0].Line.Score)
	second := scoreCP(candidates[1].Line.Score)
	if best-second >= 80 {
		return true, "clear_best"
	}
	dests := map[string]int{}
	pieces := map[string]int{}
	allCapture := true
	allDevelop := true
	for _, c := range candidates {
		dests[c.DestSquare]++
		pieces[c.PieceName]++
		if len(c.Line.PV) > 0 {
			// crude: captures often have x in SAN
		}
		if c.PieceName != "pawn" && c.PieceName != "knight" && c.PieceName != "bishop" {
			allDevelop = false
		}
		if !containsRune(c.SANVariants[0], 'x') {
			allCapture = false
		}
	}
	if len(dests) == 1 {
		return false, "same_destination"
	}
	if len(pieces) == 1 {
		return false, "same_piece"
	}
	if allCapture {
		return false, "tactics"
	}
	if allDevelop {
		return false, "development"
	}
	return false, "general"
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func scoreCP(s engine.PackedScore) int {
	if s.Mate != nil {
		n := *s.Mate
		if n > 0 {
			return 100000 - n
		}
		return -100000 - n
	}
	if s.CP != nil {
		return *s.CP
	}
	return 0
}

func computeInRealDanger(ctx context.Context, analysis engine.AnalysisEngine, pos *chess.Position, threats ThreatFacts, nodes int) bool {
	if pos.IsCheck() {
		return true
	}
	if len(threats.Hanging) > 0 {
		return true
	}
	line := threats.NullMoveLine
	if line == nil {
		return false
	}
	if mateThreatensPlayer(line.ScoreWhite, pos.Turn()) {
		return true
	}
	if capturesHanging(threats) {
		return true
	}
	cur, err := analysis.EvaluateBoard(ctx, pos, nodes)
	if err != nil {
		return false
	}
	swing := evalSwingAgainstPlayer(cur.Score, line.ScoreWhite, pos.Turn())
	return swing >= 150
}

func mateThreatensPlayer(whitePOV engine.PackedScore, player chess.Color) bool {
	if whitePOV.Mate == nil {
		return false
	}
	m := *whitePOV.Mate
	if player == chess.White {
		return m < 0
	}
	return m > 0
}

func capturesHanging(threats ThreatFacts) bool {
	if threats.NullMovePVUCI == "" || len(threats.Hanging) == 0 {
		return false
	}
	uci := threats.NullMovePVUCI
	if len(uci) < 4 {
		return false
	}
	dest := uci[2:4]
	for _, h := range threats.Hanging {
		if h.Square == dest {
			return true
		}
	}
	return false
}

func evalSwingAgainstPlayer(cur, after engine.PackedScore, player chess.Color) int {
	curCP := whitePOVToPlayer(cur, player)
	afterCP := whitePOVToPlayer(after, player)
	return curCP - afterCP
}

func whitePOVToPlayer(white engine.PackedScore, player chess.Color) int {
	cp := scoreCP(engine.WhitePOV(white, chess.White))
	if player == chess.Black {
		return -cp
	}
	return cp
}