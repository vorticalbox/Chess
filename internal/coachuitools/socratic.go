package coachuitools

import (
	"log/slog"
	"regexp"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/planchat"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/socratichint"
)

// FilterContext configures Socratic stripping for validated ui_actions.
type FilterContext struct {
	Mode        Mode
	AllowAnswer bool
	PlanFacts   *plancoach.PlanCoachFacts
	HintData    *socratichint.HintData
	PlayerText  string
	Logger      *slog.Logger
}

// FilterSocratic applies non-leakage rules; legality is assumed already checked.
func FilterSocratic(pos *chess.Position, actions []UIAction, ctx FilterContext) []UIAction {
	if len(actions) == 0 {
		return nil
	}
	if ctx.AllowAnswer || ctx.Mode == ModePlanAnswer || ctx.Mode == ModeHintReveal {
		return actions
	}
	var out []UIAction
	for _, a := range actions {
		if drop, reason := shouldDropAction(pos, a, ctx); drop {
			logSocraticStrip(ctx, a, reason)
			continue
		}
		out = append(out, a)
	}
	return out
}

func shouldDropAction(pos *chess.Position, action UIAction, ctx FilterContext) (bool, string) {
	if ctx.Mode == ModeHint {
		return shouldDropHintAction(pos, action, ctx)
	}
	return shouldDropPlanAction(pos, action, ctx)
}

func shouldDropPlanAction(pos *chess.Position, action UIAction, ctx FilterContext) (bool, string) {
	facts := ctx.PlanFacts
	mentioned := playerMentionedUCIs(pos, ctx.PlayerText)

	switch a := action.(type) {
	case OpenForkAction:
		for _, seed := range a.SeedMoves {
			if !seedMentioned(pos, seed, mentioned, ctx.PlayerText) {
				return true, "open_fork seed not mentioned by player"
			}
			if facts != nil {
				if planSeedLeak(*facts, mentioned, ctx.PlayerText, seed) {
					return true, "open_fork seeds withheld best move"
				}
			}
		}
		return false, ""
	}

	if facts == nil {
		return false, ""
	}

	disclosed := pointerDisclosedSquares(*facts)
	switch a := action.(type) {
	case HighlightSquaresAction:
		for _, sq := range a.Squares {
			if planSquareLeak(*facts, disclosed, sq) {
				return true, "highlight targets withheld best-move square"
			}
		}
	case DrawArrowsAction:
		for _, ar := range a.Arrows {
			if planArrowLeak(pos, *facts, ar) {
				return true, "arrow reveals withheld best move"
			}
		}
	case ShowLineAction:
		if len(a.Moves) > 0 && planShowLineLeak(*facts, mentioned, ctx.PlayerText, a.Moves[0]) {
			return true, "show_line starts with withheld best move"
		}
	}
	return false, ""
}

func shouldDropHintAction(pos *chess.Position, action UIAction, ctx FilterContext) (bool, string) {
	data := ctx.HintData
	if data == nil {
		return false, ""
	}
	mentioned := playerMentionedUCIs(pos, ctx.PlayerText)
	bannedSq := hintBannedSquares(*data)

	switch a := action.(type) {
	case HighlightSquaresAction:
		for _, sq := range a.Squares {
			if bannedSq[strings.ToLower(sq)] {
				return true, "hint highlight uses banned destination or origin square"
			}
		}
	case DrawArrowsAction:
		for _, ar := range a.Arrows {
			if bannedSq[strings.ToLower(ar.From)] || bannedSq[strings.ToLower(ar.To)] {
				return true, "hint arrow uses banned destination or origin square"
			}
		}
	case ShowLineAction:
		if len(a.Moves) > 0 && hintMoveTokenBanned(*data, a.Moves[0]) {
			return true, "show_line references banned hint move"
		}
		if len(a.Frames) > 0 {
			f := a.Frames[0]
			if bannedSq[strings.ToLower(f.From)] || bannedSq[strings.ToLower(f.To)] {
				return true, "show_line uses banned hint squares"
			}
		}
	case OpenForkAction:
		for _, seed := range a.SeedMoves {
			if !seedMentioned(pos, seed, mentioned, ctx.PlayerText) {
				return true, "open_fork seed not mentioned by player"
			}
			if hintMoveTokenBanned(*data, seed) {
				return true, "open_fork seeds banned hint move"
			}
		}
	}
	return false, ""
}

func hintBannedSquares(data socratichint.HintData) map[string]bool {
	out := map[string]bool{}
	for sq := range data.DestSquares {
		out[strings.ToLower(sq)] = true
	}
	for _, c := range data.Candidates {
		if c.Origin != "" {
			out[strings.ToLower(c.Origin)] = true
		}
		if c.DestSquare != "" {
			out[strings.ToLower(c.DestSquare)] = true
		}
	}
	return out
}

func hintMoveTokenBanned(data socratichint.HintData, san string) bool {
	san = strings.TrimRight(strings.TrimSpace(san), "+#")
	for blocked := range data.SANBlocked {
		if strings.EqualFold(strings.TrimRight(blocked, "+#"), san) {
			return true
		}
	}
	return false
}

func pointerDisclosedSquares(facts plancoach.PlanCoachFacts) map[string]bool {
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
		addUCIToSet(out, ply.UCI)
		addUCIToSet(out, ply.RefutationUCI)
		if ply.PunishingFacts != nil {
			out[strings.ToLower(ply.PunishingFacts.FromSquare)] = true
			out[strings.ToLower(ply.PunishingFacts.ToSquare)] = true
		}
	}
	return out
}

func addUCIToSet(out map[string]bool, uci string) {
	uci = strings.ToLower(strings.TrimSpace(uci))
	if len(uci) >= 4 {
		out[uci[0:2]] = true
		out[uci[2:4]] = true
	}
}

func planSquareLeak(facts plancoach.PlanCoachFacts, disclosed map[string]bool, sq string) bool {
	dest := strings.ToLower(facts.BestDest)
	if dest == "" {
		return false
	}
	low := strings.ToLower(sq)
	if low != dest {
		return false
	}
	if disclosed[low] {
		return false
	}
	// Mirror VerifyBetterMoveLeak destination ban.
	if len(plancoach.VerifyBetterMoveLeak(facts, sq)) > 0 {
		return true
	}
	return false
}

func planArrowLeak(pos *chess.Position, facts plancoach.PlanCoachFacts, ar Arrow) bool {
	from := strings.ToLower(ar.From)
	to := strings.ToLower(ar.To)
	bestFrom := strings.ToLower(facts.BestOrigin)
	bestTo := strings.ToLower(facts.BestDest)
	if bestFrom != "" && bestTo != "" && from == bestFrom && to == bestTo {
		return true
	}
	if bestTo != "" && to == bestTo && playerPieceOn(pos, from) {
		return true
	}
	text := ar.From + " " + ar.To
	return len(plancoach.VerifyBetterMoveLeak(facts, text)) > 0
}

func planShowLineLeak(facts plancoach.PlanCoachFacts, mentioned map[string]struct{}, playerText, firstSAN string) bool {
	firstSAN = strings.TrimRight(strings.TrimSpace(firstSAN), "+#")
	bestSAN := strings.TrimRight(strings.TrimSpace(facts.BestSAN), "+#")
	if bestSAN != "" && strings.EqualFold(firstSAN, bestSAN) {
		return !bestMoveMentioned(facts, mentioned, playerText)
	}
	return len(plancoach.VerifyBetterMoveLeak(facts, firstSAN)) > 0
}

func planSeedLeak(facts plancoach.PlanCoachFacts, mentioned map[string]struct{}, playerText, seedSAN string) bool {
	seedSAN = strings.TrimRight(strings.TrimSpace(seedSAN), "+#")
	bestSAN := strings.TrimRight(strings.TrimSpace(facts.BestSAN), "+#")
	if bestSAN == "" {
		return false
	}
	if !strings.EqualFold(seedSAN, bestSAN) {
		return len(plancoach.VerifyBetterMoveLeak(facts, seedSAN)) > 0
	}
	return !bestMoveMentioned(facts, mentioned, playerText)
}

func bestMoveMentioned(facts plancoach.PlanCoachFacts, mentioned map[string]struct{}, playerText string) bool {
	if facts.BestUCI != "" {
		if _, ok := mentioned[strings.ToLower(facts.BestUCI)]; ok {
			return true
		}
	}
	if facts.BestSAN != "" && containsMoveToken(playerText, strings.TrimRight(facts.BestSAN, "+#")) {
		return true
	}
	return false
}

func playerPieceOn(pos *chess.Position, sq string) bool {
	if pos == nil || pos.Board() == nil {
		return false
	}
	square, ok := parseSquareName(sq)
	if !ok {
		return false
	}
	piece := pos.Board().Piece(square)
	if piece == chess.NoPiece {
		return false
	}
	return piece.Color() == pos.Turn()
}

func parseSquareName(sq string) (chess.Square, bool) {
	sq = strings.ToLower(strings.TrimSpace(sq))
	if len(sq) != 2 {
		return chess.NoSquare, false
	}
	file, rank := sq[0], sq[1]
	if file < 'a' || file > 'h' || rank < '1' || rank > '8' {
		return chess.NoSquare, false
	}
	return chess.Square(int(rank-'1')*8 + int(file-'a')), true
}

func playerMentionedUCIs(pos *chess.Position, text string) map[string]struct{} {
	out := map[string]struct{}{}
	if pos == nil || strings.TrimSpace(text) == "" {
		return out
	}
	ext := planchat.ExtractChatMoves(pos, text)
	if ext.Kind == planchat.ExtractLine {
		for _, u := range ext.UCIMoves {
			out[strings.ToLower(u)] = struct{}{}
		}
	}
	for _, tok := range scanMoveTokens(text) {
		if uci := resolveSingleMoveUCI(pos, tok); uci != "" {
			out[strings.ToLower(uci)] = struct{}{}
		}
	}
	return out
}

var (
	uciTokenRE   = regexp.MustCompile(`(?i)\b([a-h][1-8][a-h][1-8][qrbn]?)\b`)
	wordTokenRE  = regexp.MustCompile(`[A-Za-z0-9+#=O]+`)
	sanGrammarRE = regexp.MustCompile(
		`^(?i)(?:([RNBQKP]?)([a-h]?)(\d?)(x?)([a-h])(\d)(?:=([QRBN]))?|(O-O(?:-O)?))(?:[+#!?]|e\.p\.)*$`,
	)
)

func scanMoveTokens(text string) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(tok string) {
		tok = normalizeMoveToken(tok)
		if tok == "" {
			return
		}
		key := strings.ToLower(tok)
		if _, ok := seen[key]; ok {
			return
		}
		if uciTokenRE.MatchString(tok) || chess.SAN().ValidateSyntax(tok) == nil {
			seen[key] = struct{}{}
			out = append(out, tok)
		}
	}
	for _, m := range uciTokenRE.FindAllString(text, -1) {
		add(m)
	}
	for _, w := range wordTokenRE.FindAllString(text, -1) {
		add(w)
	}
	return out
}

func normalizeMoveToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.Trim(tok, `"'`)
	tok = strings.TrimRight(tok, "?!.,;:")
	for strings.HasSuffix(tok, "!") || strings.HasSuffix(tok, "?") {
		tok = strings.TrimRight(tok, "?!")
	}
	return strings.TrimSpace(tok)
}

func resolveSingleMoveUCI(pos *chess.Position, tok string) string {
	if pos == nil {
		return ""
	}
	sanCodec := chess.SAN()
	uciCodec := chess.UCI()
	if uciTokenRE.MatchString(tok) {
		move, err := uciCodec.Decode(pos, tok)
		if err != nil || !pos.IsLegal(move) {
			return ""
		}
		uci, err := uciCodec.Encode(pos, move)
		if err != nil {
			return ""
		}
		return uci
	}
	if sanGrammarRE.MatchString(tok) {
		count := 0
		var only chess.Move
		for _, m := range pos.LegalMoves() {
			san, err := sanCodec.Encode(pos, m)
			if err != nil {
				continue
			}
			san = strings.TrimRight(san, "+#")
			t := strings.TrimRight(tok, "+#")
			if strings.EqualFold(san, t) {
				count++
				only = m
			}
		}
		if count != 1 {
			return ""
		}
		uci, err := uciCodec.Encode(pos, only)
		if err != nil {
			return ""
		}
		return uci
	}
	return ""
}

func seedMentioned(pos *chess.Position, seedSAN string, mentioned map[string]struct{}, playerText string) bool {
	uci := resolveSingleMoveUCI(pos, seedSAN)
	if uci != "" {
		if _, ok := mentioned[strings.ToLower(uci)]; ok {
			return true
		}
	}
	token := strings.TrimRight(strings.TrimSpace(seedSAN), "+#")
	if containsMoveToken(playerText, token) {
		return true
	}
	return false
}

func containsMoveToken(text, token string) bool {
	if token == "" {
		return false
	}
	re := regexp.MustCompile(`(?i)(?:\b|\s)` + regexp.QuoteMeta(token) + `(?:\b|[+#])`)
	return re.MatchString(text)
}

func logSocraticStrip(ctx FilterContext, action UIAction, reason string) {
	if ctx.Logger == nil {
		return
	}
	ctx.Logger.Warn("coach ui socratic strip",
		"coach_ui_socratic_strip", true,
		"action", actionTypeName(action),
		"reason", reason,
		"mode", string(ctx.Mode),
	)
}

func actionTypeName(action UIAction) string {
	switch a := action.(type) {
	case HighlightSquaresAction:
		return a.Type
	case DrawArrowsAction:
		return a.Type
	case ShowLineAction:
		return a.Type
	case OpenForkAction:
		return a.Type
	default:
		return "unknown"
	}
}