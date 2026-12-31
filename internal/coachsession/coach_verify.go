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
	allowedSquares := squaresOnBoards(facts.FENBefore, facts.FENAfter)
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

func squaresOnBoards(fens ...string) map[string]bool {
	out := map[string]bool{}
	for _, fen := range fens {
		if fen == "" {
			continue
		}
		if _, err := chess.ParseFEN(fen); err != nil {
			continue
		}
		for file := 'a'; file <= 'h'; file++ {
			for rank := 1; rank <= 8; rank++ {
				sq := string([]byte{byte(file), byte('0' + rank)})
				out[sq] = true
			}
		}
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