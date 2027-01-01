package socratichint

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/corentings/chess/v3"
)

var (
	hintSquareRe   = regexp.MustCompile(`\b[a-h][1-8]\b`)
	hintUCIRe      = regexp.MustCompile(`(?i)\b[a-h][1-8][a-h][1-8][qrbn]?\b`)
	hintCASTLERe   = regexp.MustCompile(`(?i)\b(?:castle|castling)\b`)
)

// VerifySocraticHint enforces design.md §3 checks 1–6.
func VerifySocraticHint(data HintData, pos *chess.Position, text string) []string {
	_ = pos
	text = strings.TrimSpace(text)
	var errs []string
	if text == "" {
		return []string{"empty hint text"}
	}
	if n := sentenceCount(text); n < 1 || n > 2 {
		errs = append(errs, fmt.Sprintf("want 1-2 sentences, got %d", n))
	}
	errs = append(errs, verifyNoTopMoves(data, text)...)
	errs = append(errs, verifyDestSquares(data, text)...)
	errs = append(errs, verifyCandidatePieces(data, text)...)
	errs = append(errs, verifyDescriptivePhrasing(data, text)...)
	return errs
}

func verifyNoTopMoves(data HintData, text string) []string {
	var errs []string
	lower := strings.ToLower(text)
	for san := range data.SANBlocked {
		if san == "" {
			continue
		}
		pat := regexp.MustCompile(`\b` + regexp.QuoteMeta(san) + `[+#]?\b`)
		if pat.MatchString(text) {
			errs = append(errs, fmt.Sprintf("leaked SAN %q", san))
		}
	}
	for uci := range data.UCIBlocked {
		if uci == "" {
			continue
		}
		if hintUCIRe.MatchString(lower) && strings.Contains(lower, strings.ToLower(uci)) {
			// word-boundary UCI match
			uciPat := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(uci) + `\b`)
			if uciPat.MatchString(text) {
				errs = append(errs, fmt.Sprintf("leaked UCI %q", uci))
			}
		}
	}
	// Castle SAN tokens among top moves
	for san := range data.SANBlocked {
		if strings.HasPrefix(san, "O-O") {
			if strings.Contains(text, san) {
				errs = append(errs, fmt.Sprintf("leaked SAN %q", san))
			}
		}
	}
	return errs
}

func verifyDestSquares(data HintData, text string) []string {
	var errs []string
	for _, sq := range hintSquareRe.FindAllString(text, -1) {
		low := strings.ToLower(sq)
		if _, banned := data.DestSquares[low]; banned {
			errs = append(errs, fmt.Sprintf("mentioned banned destination square %q", sq))
		}
	}
	return errs
}

func verifyCandidatePieces(data HintData, text string) []string {
	lower := strings.ToLower(text)
	var errs []string

	if hintCASTLERe.MatchString(lower) {
		errs = append(errs, "action verb leak: castle")
	}

	actionPrefixes := []string{
		"move your", "play your", "develop your", "push your pawn",
	}
	for _, prefix := range actionPrefixes {
		if strings.Contains(lower, prefix) {
			errs = append(errs, fmt.Sprintf("action verb leak: %q", prefix))
		}
	}

	for piece := range data.MovedPieces {
		putPatterns := []string{
			"put your " + piece,
			"bring your " + piece,
			"retreat your " + piece,
			"slide your " + piece,
			"place your " + piece,
		}
		for _, p := range putPatterns {
			if strings.Contains(lower, p) {
				errs = append(errs, fmt.Sprintf("action verb leak: %q", p))
			}
		}
		opponentOK := opponentAttributed(lower, piece)
		if opponentOK {
			continue
		}
		playerPatterns := []string{
			"your " + piece,
			"the " + piece,
		}
		for _, p := range playerPatterns {
			if strings.Contains(lower, p) {
				errs = append(errs, fmt.Sprintf("named candidate player piece %q", piece))
			}
		}
	}
	return errs
}

func opponentAttributed(lower, piece string) bool {
	idx := strings.Index(lower, piece)
	for idx >= 0 {
		start := idx
		if start > 0 {
			prefix := lower[max(0, start-24):start]
			if strings.Contains(prefix, "their ") || strings.Contains(prefix, "opponent") ||
				strings.Contains(prefix, "opponent's") || strings.Contains(prefix, "enemy ") {
				return true
			}
		}
		rest := lower[idx+len(piece):]
		if strings.HasPrefix(strings.TrimSpace(rest), "'s") {
			before := lower[max(0, start-12):start]
			if strings.Contains(before, "opponent") {
				return true
			}
		}
		next := strings.Index(lower[idx+1:], piece)
		if next < 0 {
			break
		}
		idx = idx + 1 + next
	}
	return false
}

func verifyDescriptivePhrasing(data HintData, text string) []string {
	lower := strings.ToLower(text)
	var errs []string
	patterns := []string{
		"in front of your king",
		"next to your king",
		"behind your pawn",
		"to the corner",
		"to safety",
	}
	for _, p := range patterns {
		if strings.Contains(lower, p) {
			errs = append(errs, fmt.Sprintf("descriptive phrasing leak: %q", p))
		}
	}
	for piece := range data.MovedPieces {
		if strings.Contains(lower, "take back with your "+piece) {
			errs = append(errs, fmt.Sprintf("descriptive phrasing leak: take back with your %s", piece))
		}
		if strings.Contains(lower, piece+" in front of your king") {
			errs = append(errs, "descriptive phrasing leak matching candidate piece")
		}
	}
	return errs
}

func sentenceCount(text string) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	count := 0
	var chunk strings.Builder
	flush := func() {
		if strings.TrimSpace(chunk.String()) != "" {
			count++
		}
		chunk.Reset()
	}
	for i, r := range text {
		chunk.WriteRune(r)
		if r == '.' || r == '?' || r == '!' {
			if r == '.' && i > 0 && abbreviationBoundary(text, i) {
				continue
			}
			flush()
		}
	}
	if strings.TrimSpace(chunk.String()) != "" {
		count++
	}
	if count == 0 {
		return 1
	}
	return count
}

func abbreviationBoundary(text string, dotIdx int) bool {
	start := dotIdx
	for start > 0 && unicode.IsLetter(rune(text[start-1])) {
		start--
	}
	word := text[start:dotIdx]
	switch strings.ToLower(word) {
	case "mr", "mrs", "ms", "dr", "prof", "st", "vs", "etc", "e", "g":
		return true
	default:
		return false
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}