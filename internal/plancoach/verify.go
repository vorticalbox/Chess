package plancoach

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

// VerifyPlanOutput checks coaching prose against verified plan facts.
// An empty return slice means the text passed.
func VerifyPlanOutput(facts PlanCoachFacts, level Level, text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{"empty coaching text"}
	}
	var errs []string
	errs = append(errs, verifyGrounding(facts, text)...)
	if level == LevelNudge || level == LevelPointer {
		errs = append(errs, verifyBetterMoveLeak(facts, text)...)
	}
	return errs
}

// VerifyBetterMoveLeak reports withheld best-move leaks for non-answer coaching.
func VerifyBetterMoveLeak(facts PlanCoachFacts, text string) []string {
	return verifyBetterMoveLeak(facts, text)
}

// VerifyPlanGrounding reports unknown SAN/UCI/square mentions for one fact set.
func VerifyPlanGrounding(facts PlanCoachFacts, text string) []string {
	return verifyGrounding(facts, text)
}

// VerifyPlanChatGrounding unions allowed tokens from the live board and each
// non-nil plan fact set, then checks text against that union.
func VerifyPlanChatGrounding(liveFEN string, activePlanFacts, chatLineFacts *PlanCoachFacts, text string) []string {
	allowedSq := map[string]bool{}
	allowedSAN := map[string]bool{}
	allowedUCI := map[string]bool{}
	addLiveBoardSquares(liveFEN, allowedSq)
	if activePlanFacts != nil {
		mergeBoolMap(allowedSq, allowedGroundingSquares(*activePlanFacts))
		mergeBoolMap(allowedSAN, allowedGroundingSAN(*activePlanFacts))
		mergeBoolMap(allowedUCI, allowedGroundingUCI(*activePlanFacts))
	}
	if chatLineFacts != nil {
		mergeBoolMap(allowedSq, allowedGroundingSquares(*chatLineFacts))
		mergeBoolMap(allowedSAN, allowedGroundingSAN(*chatLineFacts))
		mergeBoolMap(allowedUCI, allowedGroundingUCI(*chatLineFacts))
	}
	return groundingErrors(text, allowedSq, allowedSAN, allowedUCI)
}

func verifyGrounding(facts PlanCoachFacts, text string) []string {
	return groundingErrors(text, allowedGroundingSquares(facts), allowedGroundingSAN(facts), allowedGroundingUCI(facts))
}

func groundingErrors(text string, allowedSq, allowedSAN, allowedUCI map[string]bool) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{"empty coaching text"}
	}
	var errs []string
	lower := strings.ToLower(text)

	for _, sq := range squareRe.FindAllString(text, -1) {
		if !allowedSq[strings.ToLower(sq)] {
			errs = append(errs, fmt.Sprintf("unknown square %q", sq))
		}
	}
	for _, uci := range uciRe.FindAllString(lower, -1) {
		if !allowedUCI[uci] {
			errs = append(errs, fmt.Sprintf("unknown uci %q", uci))
		}
	}
	for _, san := range sanToken.FindAllString(text, -1) {
		san = strings.TrimRight(san, "+#")
		if san == "" || san == "x" || squareRe.MatchString(san) {
			continue
		}
		if !allowedSAN[san] && !sanAllowedLoose(san, allowedSAN) {
			errs = append(errs, fmt.Sprintf("unknown san %q", san))
		}
	}
	return errs
}

func mergeBoolMap(dst, src map[string]bool) {
	for k, v := range src {
		if v {
			dst[k] = true
		}
	}
}

func addLiveBoardSquares(fen string, out map[string]bool) {
	if fen == "" {
		return
	}
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return
	}
	for sq := chess.A1; sq <= chess.H8; sq++ {
		if pos.Board().Piece(sq) != chess.NoPiece {
			out[sq.String()] = true
		}
	}
}

func allowedGroundingSquares(facts PlanCoachFacts) map[string]bool {
	out := map[string]bool{}
	addOccupied := func(fen string) {
		if fen == "" {
			return
		}
		pos, err := chess.ParseFEN(fen)
		if err != nil {
			return
		}
		for sq := chess.A1; sq <= chess.H8; sq++ {
			if pos.Board().Piece(sq) != chess.NoPiece {
				out[sq.String()] = true
			}
		}
	}
	for _, fen := range facts.PlanFENs {
		addOccupied(fen)
	}
	addFromText := func(text string) {
		for _, sq := range squareRe.FindAllString(text, -1) {
			out[strings.ToLower(sq)] = true
		}
	}
	for _, ply := range facts.Result.Plies {
		addFromText(ply.SAN)
		addFromText(ply.RefutationSAN)
		addFromText(ply.BestReplySAN)
		for _, s := range ply.RefutationLineSAN {
			addFromText(s)
		}
		for _, s := range ply.BestReplyLineSAN {
			addFromText(s)
		}
		addUCISquares(out, ply.UCI)
		addUCISquares(out, ply.RefutationUCI)
		addUCISquares(out, ply.BestReplyUCI)
		if ply.PunishingFacts != nil {
			pf := ply.PunishingFacts
			out[strings.ToLower(pf.FromSquare)] = true
			out[strings.ToLower(pf.ToSquare)] = true
		}
	}
	if levelAllowsBestMove(LevelAnswer) {
		addFromText(facts.BestSAN)
		addUCISquares(out, facts.BestUCI)
		for _, san := range facts.BestPV {
			addFromText(san)
		}
	}
	return out
}

func levelAllowsBestMove(level Level) bool {
	return level == LevelAnswer
}

func addUCISquares(out map[string]bool, uci string) {
	uci = strings.ToLower(strings.TrimSpace(uci))
	if len(uci) >= 4 {
		out[uci[0:2]] = true
		out[uci[2:4]] = true
	}
}

func allowedGroundingSAN(facts PlanCoachFacts) map[string]bool {
	out := map[string]bool{}
	addSAN := func(s string) {
		s = strings.TrimSpace(strings.TrimRight(s, "+#"))
		if s != "" {
			out[s] = true
		}
	}
	for _, ply := range facts.Result.Plies {
		addSAN(ply.SAN)
		addSAN(ply.RefutationSAN)
		addSAN(ply.BestReplySAN)
		for _, s := range ply.RefutationLineSAN {
			addSAN(s)
		}
		for _, s := range ply.BestReplyLineSAN {
			addSAN(s)
		}
	}
	addSAN(facts.BestSAN)
	for _, s := range facts.BestPV {
		addSAN(s)
	}
	addSAN(facts.MissedOpponentReply)
	return out
}

func allowedGroundingUCI(facts PlanCoachFacts) map[string]bool {
	out := map[string]bool{}
	add := func(u string) {
		u = strings.ToLower(strings.TrimSpace(u))
		if u != "" {
			out[u] = true
		}
	}
	for _, ply := range facts.Result.Plies {
		add(ply.UCI)
		add(ply.RefutationUCI)
		add(ply.BestReplyUCI)
	}
	add(facts.BestUCI)
	add(facts.BreakPlayerUCI)
	return out
}

func sanAllowedLoose(san string, allowed map[string]bool) bool {
	for k := range allowed {
		if k != "" && (strings.Contains(k, san) || strings.Contains(san, k)) {
			return true
		}
	}
	return false
}

func nudgePointerFactSquares(facts PlanCoachFacts) map[string]bool {
	out := map[string]bool{}
	if facts.TroubleFrom != "" {
		out[strings.ToLower(facts.TroubleFrom)] = true
	}
	if facts.TroubleTo != "" {
		out[strings.ToLower(facts.TroubleTo)] = true
	}
	if facts.Punishing != nil {
		out[strings.ToLower(facts.Punishing.FromSquare)] = true
		out[strings.ToLower(facts.Punishing.ToSquare)] = true
	}
	for _, ply := range facts.Result.Plies {
		if facts.BreakPly >= 0 && ply.PlyIndex > facts.BreakPly {
			break
		}
		addUCISquares(out, ply.UCI)
		for _, sq := range squareRe.FindAllString(ply.SAN, -1) {
			out[strings.ToLower(sq)] = true
		}
		addUCISquares(out, ply.RefutationUCI)
		for _, sq := range squareRe.FindAllString(ply.RefutationSAN, -1) {
			out[strings.ToLower(sq)] = true
		}
		if ply.PunishingFacts != nil {
			out[strings.ToLower(ply.PunishingFacts.FromSquare)] = true
			out[strings.ToLower(ply.PunishingFacts.ToSquare)] = true
		}
	}
	return out
}

func verifyBetterMoveLeak(facts PlanCoachFacts, text string) []string {
	if facts.BestSAN == "" && facts.BestUCI == "" {
		return nil
	}
	factSq := nudgePointerFactSquares(facts)
	var errs []string
	lower := strings.ToLower(text)

	bestSAN := strings.TrimRight(strings.TrimSpace(facts.BestSAN), "+#")
	if bestSAN != "" && containsToken(text, bestSAN) {
		errs = append(errs, fmt.Sprintf("leaked best move SAN %q", facts.BestSAN))
	}
	if facts.BestUCI != "" {
		uciLower := strings.ToLower(facts.BestUCI)
		for _, uci := range uciRe.FindAllString(lower, -1) {
			if uci == uciLower {
				errs = append(errs, fmt.Sprintf("leaked best move UCI %q", facts.BestUCI))
				break
			}
		}
	}
	for _, san := range facts.BestPV {
		s := strings.TrimRight(strings.TrimSpace(san), "+#")
		if s != "" && s != bestSAN && containsToken(text, s) {
			errs = append(errs, fmt.Sprintf("leaked best-line SAN %q", san))
		}
	}

	checkSqLeak := func(sq, label string) {
		if sq == "" || factSq[strings.ToLower(sq)] {
			return
		}
		if squareMentioned(text, sq) {
			errs = append(errs, fmt.Sprintf("leaked best-move %s square %q", label, sq))
		}
	}
	checkSqLeak(facts.BestDest, "destination")
	checkSqLeak(facts.BestOrigin, "origin")

	errs = append(errs, equivalentPhrasingLeaks(facts, text, factSq)...)
	return dedupeErrors(errs)
}

func squareMentioned(text, sq string) bool {
	sq = strings.ToLower(sq)
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(sq) + `\b`)
	return re.MatchString(strings.ToLower(text))
}

func containsToken(text, token string) bool {
	if token == "" {
		return false
	}
	re := regexp.MustCompile(`(?i)(?:\b|\s)` + regexp.QuoteMeta(token) + `(?:\b|[+#])`)
	return re.MatchString(text)
}

func equivalentPhrasingLeaks(facts PlanCoachFacts, text string, factSq map[string]bool) []string {
	if facts.BestPiece == "" {
		return nil
	}
	var errs []string
	lower := strings.ToLower(text)
	dest := strings.ToLower(facts.BestDest)
	origin := strings.ToLower(facts.BestOrigin)
	piece := strings.ToLower(facts.BestPiece)
	captured := strings.ToLower(facts.BestCapturedPiece)

	patterns := []string{
		fmt.Sprintf(`(?i)\b(?:your|the)\s+%s\b[^.?!]{0,40}\b(?:to|onto|on)\s+%s\b`, regexp.QuoteMeta(piece), regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\b%s\s+to\s+%s\b`, regexp.QuoteMeta(piece), regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\bcapture\s+on\s+%s\b`, regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\btake\s+(?:the\s+)?%s\s+on\s+%s\b`, regexp.QuoteMeta(captured), regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\bwith\s+(?:your|the)\s+%s\b[^.?!]{0,30}\b%s\b`, regexp.QuoteMeta(piece), regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\bpawn\s+to\s+%s\b`, regexp.QuoteMeta(dest)),
		fmt.Sprintf(`(?i)\bpush(?:ing)?\s+to\s+%s\b`, regexp.QuoteMeta(dest)),
	}
	if captured != "" && dest != "" && !factSq[dest] {
		patterns = append(patterns,
			fmt.Sprintf(`(?i)\bqueen\s+takes\b[^.?!]{0,20}\b%s\b`, regexp.QuoteMeta(dest)),
			fmt.Sprintf(`(?i)\btakes?\s+on\s+%s\b`, regexp.QuoteMeta(dest)),
		)
	}
	if dest != "" && !factSq[dest] {
		for _, p := range patterns {
			if re, err := regexp.Compile(p); err == nil && re.MatchString(lower) {
				errs = append(errs, "equivalent phrasing leak for withheld best move")
				break
			}
		}
	}
	if dest != "" && !factSq[dest] && strings.Contains(lower, piece) && strings.Contains(lower, " on "+dest) {
		errs = append(errs, "equivalent phrasing leak for withheld best move")
	}
	if origin != "" && !factSq[origin] && squareMentioned(text, origin) && strings.Contains(lower, piece) {
		errs = append(errs, fmt.Sprintf("leaked best-move origin %q with piece reference", origin))
	}
	return errs
}

func dedupeErrors(errs []string) []string {
	if len(errs) <= 1 {
		return errs
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(errs))
	for _, e := range errs {
		if seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, e)
	}
	return out
}