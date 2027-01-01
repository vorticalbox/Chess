package coachsession

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/corentings/chess/v3"
)

var (
	squareRe = regexp.MustCompile(`\b[a-h][1-8]\b`)
	uciRe    = regexp.MustCompile(`\b[a-h][1-8][a-h][1-8][qrbn]?\b`)
	sanToken = regexp.MustCompile(`\b(?:[NBRQK]?[a-h]?[1-8]?x?[a-h][1-8](?:=[NBRQ])?|O-O(?:-O)?|[+=]#?)\b`)
)

// MoveCoachFacts is the verified context for move coaching verification.
type MoveCoachFacts struct {
	FENBefore    string
	FENAfter     string
	PlayedSAN    string
	PlayedUCI    string
	GradeCode    string
	LossCP       int
	BestSAN      string
	EvalBeforeCP int
	WasCapture   bool
	WasCheck     bool
}

// VerifyMoveCoach rejects coaching text that mentions unknown moves or squares.
func VerifyMoveCoach(facts MoveCoachFacts, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("empty coaching text")
	}
	allowedSquares := allowedCoachSquares(facts)
	allowedUCI := map[string]bool{strings.ToLower(facts.PlayedUCI): true}
	allowedSAN := map[string]bool{strings.TrimSpace(facts.PlayedSAN): true}
	if gradeAllowsBestMove(facts.GradeCode) && facts.BestSAN != "" {
		allowedSAN[facts.BestSAN] = true
	}

	for _, sq := range squareRe.FindAllString(text, -1) {
		if !allowedSquares[strings.ToLower(sq)] {
			return fmt.Errorf("unknown square %q", sq)
		}
	}
	for _, uci := range uciRe.FindAllString(strings.ToLower(text), -1) {
		if !allowedUCI[uci] {
			return fmt.Errorf("unknown uci %q", uci)
		}
	}
	for _, san := range sanToken.FindAllString(text, -1) {
		san = strings.TrimRight(san, "+#")
		if san == "" || san == "x" {
			continue
		}
		if squareRe.MatchString(san) {
			continue
		}
		if !allowedSAN[san] && !sanAllowedLoose(san, allowedSAN) {
			return fmt.Errorf("unknown san %q", san)
		}
	}
	return nil
}

func allowedCoachSquares(facts MoveCoachFacts) map[string]bool {
	out := map[string]bool{}
	addTextSquares := func(text string) {
		for _, sq := range squareRe.FindAllString(text, -1) {
			out[strings.ToLower(sq)] = true
		}
	}
	uci := strings.ToLower(strings.TrimSpace(facts.PlayedUCI))
	if len(uci) >= 4 {
		out[uci[0:2]] = true
		out[uci[2:4]] = true
	}
	addOccupied := func(fen string) {
		if fen == "" {
			return
		}
		pos, err := chess.ParseFEN(fen)
		if err != nil {
			return
		}
		board := pos.Board()
		for sq := chess.A1; sq <= chess.H8; sq++ {
			if board.Piece(sq) != chess.NoPiece {
				out[sq.String()] = true
			}
		}
	}
	addOccupied(facts.FENBefore)
	addOccupied(facts.FENAfter)
	addTextSquares(facts.PlayedSAN)
	if gradeAllowsBestMove(facts.GradeCode) {
		addTextSquares(facts.BestSAN)
	}
	return out
}

func sanAllowedLoose(san string, allowed map[string]bool) bool {
	for k := range allowed {
		if k != "" && strings.Contains(k, san) || strings.Contains(san, k) {
			return true
		}
	}
	return false
}