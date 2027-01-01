package planchat

import (
	"regexp"
	"strings"

	"github.com/corentings/chess/v3"
)

var (
	reWhatIf    = regexp.MustCompile(`(?i)\bwhat if\b`)
	reWhatAbout = regexp.MustCompile(`(?i)\bwhat about\b`)
	reCouldI    = regexp.MustCompile(`(?i)\bcould i\b`)
	reMoveMy    = regexp.MustCompile(`(?i)\bmove my\b`)
	reTakeWith  = regexp.MustCompile(`(?i)\btake with\b`)
	reInstead   = regexp.MustCompile(`(?i)\binstead\b`)
	rePush      = regexp.MustCompile(`(?i)\bpush\b`)
	rePlay      = regexp.MustCompile(`(?i)\bplay\b`)
	reCapture   = regexp.MustCompile(`(?i)\bcapture\b`)

	rePastPlayed   = regexp.MustCompile(`(?i)\bplayed\b`)
	rePastPushed   = regexp.MustCompile(`(?i)\bpushed\b`)
	rePastCaptured = regexp.MustCompile(`(?i)\bcaptured\b`)

	reVagueMoveMy   = regexp.MustCompile(`(?i)\bmove my (king|queen|rook|bishop|knight|pawn)\b`)
	reVaguePushPawn = regexp.MustCompile(`(?i)\bpush(?:\s+(?:a|my)\s+)?pawn\b`)

	uciTokenRE = regexp.MustCompile(`(?i)\b([a-h][1-8][a-h][1-8][qrbn]?)\b`)

	tokenSplitRE = regexp.MustCompile(`(?i)\s*,\s*|\s+and\s+`)

	sanGrammarRE = regexp.MustCompile(
		`^(?i)(?:([RNBQKP]?)([a-h]?)(\d?)(x?)([a-h])(\d)(?:=([QRBN]))?|(O-O(?:-O)?))(?:[+#!?]|e\.p\.)*$`,
	)

	wordTokenRE = regexp.MustCompile(`[A-Za-z0-9+#=]+`)
)

// ExtractChatMoves classifies move-related content in user chat text against pos.
// pos is never mutated; all parsing applies to a cloned board.
func ExtractChatMoves(pos *chess.Position, text string) ExtractResult {
	if pos == nil || strings.TrimSpace(text) == "" {
		return ExtractResult{Kind: ExtractNone}
	}
	if userMessageRequestsReveal(text) {
		return ExtractResult{Kind: ExtractNone}
	}

	intent := hasMoveIntent(text)
	if !intent && isPastTenseMoveNarrative(text) {
		return ExtractResult{Kind: ExtractNone}
	}
	if !intent && isConceptualFollowUp(text) {
		return ExtractResult{Kind: ExtractNone}
	}
	if !intent && !isExplicitMoveOnlyMessage(text) {
		return ExtractResult{Kind: ExtractNone}
	}

	tokens := extractMoveTokens(text)
	if intent && hasVaguePieceReference(text) {
		if len(tokens) == 0 {
			return ExtractResult{Kind: ExtractAmbiguous}
		}
		switch lineResult := parseMoveLine(pos, tokens); lineResult.Kind {
		case ExtractLine, ExtractIllegal:
			return lineResult
		default:
			return ExtractResult{Kind: ExtractAmbiguous}
		}
	}

	if len(tokens) == 0 {
		if intent {
			return ExtractResult{Kind: ExtractAmbiguous}
		}
		return ExtractResult{Kind: ExtractNone}
	}

	lineResult := parseMoveLine(pos, tokens)
	switch lineResult.Kind {
	case ExtractLine, ExtractIllegal, ExtractAmbiguous:
		return lineResult
	default:
		if intent {
			return ExtractResult{Kind: ExtractAmbiguous}
		}
		return ExtractResult{Kind: ExtractNone}
	}
}

func hasMoveIntent(text string) bool {
	return reWhatIf.MatchString(text) ||
		reWhatAbout.MatchString(text) ||
		reCouldI.MatchString(text) ||
		reMoveMy.MatchString(text) ||
		reTakeWith.MatchString(text) ||
		reInstead.MatchString(text) ||
		rePush.MatchString(text) ||
		rePlay.MatchString(text) ||
		reCapture.MatchString(text)
}

func isPastTenseMoveNarrative(text string) bool {
	return rePastPlayed.MatchString(text) ||
		rePastPushed.MatchString(text) ||
		rePastCaptured.MatchString(text)
}

func isExplicitMoveOnlyMessage(text string) bool {
	words := wordTokenRE.FindAllString(text, -1)
	if len(words) == 0 {
		return false
	}
	hasMove := false
	for _, w := range words {
		w = normalizeMoveToken(w)
		if w == "" {
			continue
		}
		lower := strings.ToLower(w)
		if lower == "and" || lower == "or" {
			continue
		}
		if looksLikeMoveToken(w) {
			hasMove = true
			continue
		}
		return false
	}
	return hasMove
}

func looksLikeMoveToken(tok string) bool {
	if uciTokenRE.MatchString(tok) {
		return true
	}
	if chess.SAN().ValidateSyntax(tok) == nil {
		return true
	}
	return sanGrammarRE.MatchString(tok)
}

func isConceptualFollowUp(text string) bool {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "why ") ||
		strings.Contains(lower, "what does") ||
		strings.Contains(lower, "what did") ||
		strings.Contains(lower, "how come") ||
		strings.Contains(lower, "explain") {
		return true
	}
	if strings.Contains(lower, "break") && (strings.Contains(lower, "why") || strings.HasPrefix(strings.TrimSpace(lower), "why")) {
		return true
	}
	return false
}

func hasVaguePieceReference(text string) bool {
	if reVagueMoveMy.MatchString(text) {
		return true
	}
	if reVaguePushPawn.MatchString(text) {
		return true
	}
	if rePush.MatchString(text) && len(extractMoveTokens(text)) == 0 {
		// "what if I push" without a concrete pawn destination
		if reWhatIf.MatchString(text) || reWhatAbout.MatchString(text) || reCouldI.MatchString(text) {
			return true
		}
	}
	return false
}

func extractMoveTokens(text string) []string {
	// Prefer explicit comma / "and" separated lists after stripping intent noise.
	cleaned := text
	for _, re := range []*regexp.Regexp{reWhatIf, reWhatAbout, reCouldI, reMoveMy, reTakeWith} {
		cleaned = re.ReplaceAllString(cleaned, " ")
	}
	cleaned = rePlay.ReplaceAllString(cleaned, " ")
	cleaned = strings.TrimSpace(cleaned)

	var raw []string
	if strings.Contains(cleaned, ",") || regexp.MustCompile(`(?i)\band\b`).MatchString(cleaned) {
		for _, part := range tokenSplitRE.Split(cleaned, -1) {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			raw = append(raw, part)
		}
	}

	if len(raw) == 0 {
		raw = scanMoveTokens(text)
	} else {
		var expanded []string
		for _, part := range raw {
			expanded = append(expanded, scanMoveTokens(part)...)
		}
		if len(expanded) > 0 {
			raw = expanded
		}
	}

	if len(raw) == 0 {
		raw = scanMoveTokens(text)
	}

	out := make([]string, 0, len(raw))
	for _, tok := range raw {
		tok = normalizeMoveToken(tok)
		if tok == "" {
			continue
		}
		out = append(out, tok)
	}
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func scanMoveTokens(text string) []string {
	seen := make(map[string]struct{})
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

type tokenParseResult int

const (
	tokenNotMove tokenParseResult = iota
	tokenIllegal
	tokenAmbiguous
	tokenOK
)

func parseMoveLine(pos *chess.Position, tokens []string) ExtractResult {
	if len(tokens) == 0 || len(tokens) > 8 {
		return ExtractResult{Kind: ExtractNone}
	}

	game, err := newGameAt(pos)
	if err != nil {
		return ExtractResult{Kind: ExtractNone}
	}

	sanCodec := chess.SAN()
	uciCodec := chess.UCI()
	uciOut := make([]string, 0, len(tokens))

	for _, tok := range tokens {
		p := game.Position()
		kind, uci, illegalTok := resolveToken(p, sanCodec, uciCodec, tok)
		switch kind {
		case tokenAmbiguous:
			return ExtractResult{Kind: ExtractAmbiguous}
		case tokenIllegal:
			return ExtractResult{Kind: ExtractIllegal, Token: illegalTok}
		case tokenNotMove:
			return ExtractResult{Kind: ExtractNone}
		case tokenOK:
			move, err := uciCodec.Decode(p, uci)
			if err != nil || !p.IsLegal(move) {
				return ExtractResult{Kind: ExtractIllegal, Token: tok}
			}
			if _, err := game.Move(move, nil); err != nil {
				return ExtractResult{Kind: ExtractIllegal, Token: tok}
			}
			uciOut = append(uciOut, uci)
		}
	}

	if len(uciOut) == 0 {
		return ExtractResult{Kind: ExtractNone}
	}
	return ExtractResult{Kind: ExtractLine, UCIMoves: uciOut}
}

func resolveToken(
	pos *chess.Position,
	sanCodec, uciCodec chess.MoveTextCodec,
	tok string,
) (tokenParseResult, string, string) {
	if uciTokenRE.MatchString(tok) {
		move, err := uciCodec.Decode(pos, tok)
		if err != nil {
			if chess.SAN().ValidateSyntax(tok) == nil {
				return classifySANToken(pos, sanCodec, uciCodec, tok)
			}
			return tokenIllegal, "", tok
		}
		if move.HasTag(chess.Null) || !pos.IsLegal(move) {
			return tokenIllegal, "", tok
		}
		uci, err := uciCodec.Encode(pos, move)
		if err != nil {
			return tokenIllegal, "", tok
		}
		return tokenOK, uci, ""
	}
	return classifySANToken(pos, sanCodec, uciCodec, tok)
}

func classifySANToken(
	pos *chess.Position,
	sanCodec, uciCodec chess.MoveTextCodec,
	tok string,
) (tokenParseResult, string, string) {
	if err := sanCodec.ValidateSyntax(tok); err != nil {
		return tokenNotMove, "", ""
	}
	count, move, ok := uniqueSANMatch(pos, sanCodec, uciCodec, tok)
	switch count {
	case 0:
		return tokenIllegal, "", tok
	case 1:
		if !ok {
			return tokenIllegal, "", tok
		}
		uci, err := uciCodec.Encode(pos, move)
		if err != nil {
			return tokenIllegal, "", tok
		}
		return tokenOK, uci, ""
	default:
		return tokenAmbiguous, "", ""
	}
}

func uniqueSANMatch(
	pos *chess.Position,
	sanCodec, uciCodec chess.MoveTextCodec,
	tok string,
) (int, chess.Move, bool) {
	matches := matchingLegalMovesForSAN(pos, sanCodec, tok)
	switch len(matches) {
	case 0:
		return 0, chess.Move{}, false
	case 1:
		return 1, matches[0], true
	default:
		return len(matches), chess.Move{}, false
	}
}

type sanParts struct {
	castle     string
	piece      chess.PieceType
	originFile string
	originRank string
	dest       chess.Square
	capture    bool
	promotion  chess.PieceType
}

func parseSANParts(tok string) (sanParts, bool) {
	m := sanGrammarRE.FindStringSubmatch(strings.TrimSpace(tok))
	if len(m) == 0 {
		return sanParts{}, false
	}
	if castle := m[8]; castle != "" {
		return sanParts{castle: strings.ToUpper(castle)}, true
	}
	dest := squareFromFileRank(m[5][0], m[6][0])
	piece := sanPieceType(m[1])
	promo := sanPromotion(m[7])
	return sanParts{
		piece:      piece,
		originFile: m[2],
		originRank: m[3],
		dest:       dest,
		capture:    m[4] != "",
		promotion:  promo,
	}, true
}

func sanPieceType(letter string) chess.PieceType {
	switch strings.ToUpper(letter) {
	case "K":
		return chess.King
	case "Q":
		return chess.Queen
	case "R":
		return chess.Rook
	case "B":
		return chess.Bishop
	case "N":
		return chess.Knight
	default:
		return chess.Pawn
	}
}

func sanPromotion(letter string) chess.PieceType {
	switch strings.ToUpper(letter) {
	case "Q":
		return chess.Queen
	case "R":
		return chess.Rook
	case "B":
		return chess.Bishop
	case "N":
		return chess.Knight
	default:
		return chess.NoPieceType
	}
}

func squareFromFileRank(file, rank byte) chess.Square {
	return chess.Square((int(rank-'1')*8 + int(file-'a')))
}

func matchingLegalMovesForSAN(pos *chess.Position, sanCodec chess.MoveTextCodec, tok string) []chess.Move {
	parts, ok := parseSANParts(tok)
	if !ok {
		return nil
	}
	if parts.castle != "" {
		if move, err := sanCodec.Decode(pos, tok); err == nil && pos.IsLegal(move) {
			return []chess.Move{move}
		}
		return nil
	}
	var out []chess.Move
	for _, m := range pos.LegalMoves() {
		if moveMatchesSANParts(pos, m, parts) {
			out = append(out, m)
		}
	}
	return out
}

func moveMatchesSANParts(pos *chess.Position, m chess.Move, parts sanParts) bool {
	if m.To() != parts.dest {
		return false
	}
	fromPiece := pos.Board().Piece(m.From())
	if fromPiece.Type() != parts.piece {
		return false
	}
	if parts.originFile != "" && m.From().File().String() != parts.originFile {
		return false
	}
	if parts.originRank != "" {
		wantRank := chess.Rank(parts.originRank[0] - '1')
		if m.From().Rank() != wantRank {
			return false
		}
	}
	moveCaptures := m.HasTag(chess.Capture) || m.HasTag(chess.EnPassant)
	if parts.capture != moveCaptures {
		return false
	}
	if parts.promotion != chess.NoPieceType && m.Promotion() != parts.promotion {
		return false
	}
	return true
}

func newGameAt(pos *chess.Position) (*chess.Game, error) {
	opt, err := chess.FEN(pos.FEN())
	if err != nil {
		return nil, err
	}
	return chess.NewGame(opt), nil
}
