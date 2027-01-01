package plancheck

import (
	"fmt"
	"strconv"
	"strings"
)

// RenderPlanTemplates builds move-by-move English and an overall summary.
func RenderPlanTemplates(result Result) (moveVerdicts []string, summary string) {
	moveVerdicts = make([]string, 0, len(result.Plies))
	for _, ply := range result.Plies {
		moveVerdicts = append(moveVerdicts, renderPlyVerdict(result.HumanColor, result.StartFEN, ply))
	}
	summary = renderSummary(result)
	return moveVerdicts, summary
}

func renderPlyVerdict(humanColor, startFEN string, ply PlyResult) string {
	moveNo := plyNumberLabel(ply.PlyIndex, humanColor, startFEN)
	san := ply.SAN
	if san == "" {
		san = ply.UCI
	}
	if ply.Side == "player" {
		return renderPlayerVerdict(moveNo, san, ply)
	}
	return renderOpponentVerdict(moveNo, san, ply)
}

func renderPlayerVerdict(moveNo, san string, ply PlyResult) string {
	if ply.GradeCode == "" {
		return fmt.Sprintf("%s %s", moveNo, san)
	}
	line := fmt.Sprintf("%s %s — %s", moveNo, san, ply.GradeLabel)
	if ply.LossCP > 0 {
		line += fmt.Sprintf(" (-%d cp)", ply.LossCP)
	}
	if ply.RefutationSAN != "" && ply.PunishingFacts != nil {
		line += ". " + punishSentence(ply)
	} else if ply.RefutationSAN != "" {
		line += fmt.Sprintf(". Best reply: %s.", ply.RefutationSAN)
	}
	return line
}

func punishSentence(ply PlyResult) string {
	f := ply.PunishingFacts
	piece := pieceName(f.Piece)
	if f.IsCapture && f.CapturedPiece != "" {
		return fmt.Sprintf("%s's %s on %s captures your %s with %s.",
			colorNameForPiece(f.Piece), piece, f.FromSquare, pieceName(f.CapturedPiece), ply.RefutationSAN)
	}
	if f.GivesCheck {
		return fmt.Sprintf("%s's %s on %s delivers %s.",
			colorNameForPiece(f.Piece), piece, f.FromSquare, ply.RefutationSAN)
	}
	return fmt.Sprintf("%s's %s plays %s.", colorNameForPiece(f.Piece), piece, ply.RefutationSAN)
}

func renderOpponentVerdict(moveNo, san string, ply PlyResult) string {
	switch ply.OppClass {
	case "forced":
		return fmt.Sprintf("%s %s — forced reply.", moveNo, san)
	case "best":
		return fmt.Sprintf("%s %s — best reply.", moveNo, san)
	case "reasonable":
		line := fmt.Sprintf("%s %s — reasonable but not forced.", moveNo, san)
		if ply.BestReplySAN != "" {
			line += fmt.Sprintf(" %s was stronger.", ply.BestReplySAN)
		}
		return line
	case "mistake":
		line := fmt.Sprintf("%s %s — a mistake you're hoping for.", moveNo, san)
		if ply.BestReplySAN != "" {
			line += fmt.Sprintf(" %s was stronger.", ply.BestReplySAN)
		}
		return line
	default:
		return fmt.Sprintf("%s %s", moveNo, san)
	}
}

func renderSummary(result Result) string {
	if result.Holds {
		base := "Your plan holds."
		if result.OpponentHadBetter {
			base = "Your plan holds, though your opponent had stronger tries."
		}
		if mentionsMate(result) {
			base += " The line includes a mating threat if they err."
		}
		return base
	}
	if result.BreakPly == nil {
		return "Your plan does not hold."
	}
	idx := *result.BreakPly
	if idx >= len(result.Plies) {
		return "Your plan does not hold."
	}
	ply := result.Plies[idx]
	moveNo := plyNumberLabel(idx, result.HumanColor, result.StartFEN)
	san := ply.SAN
	if san == "" {
		san = ply.UCI
	}
	switch result.BreakKind {
	case "hopeful_opponent_move":
		if ply.BestReplySAN != "" {
			return fmt.Sprintf("Your plan breaks when your opponent avoids the mistake at %s (%s); %s refutes the line.",
				moveNo, san, ply.BestReplySAN)
		}
		return fmt.Sprintf("Your plan breaks at %s (%s) because a stronger reply refutes it.", moveNo, san)
	default:
		return fmt.Sprintf("Your plan breaks on your move at %s (%s).", moveNo, san)
	}
}

func mentionsMate(result Result) bool {
	for _, ply := range result.Plies {
		if ply.SAN != "" && strings.Contains(ply.SAN, "#") {
			return true
		}
		for _, s := range ply.BestReplyLineSAN {
			if strings.Contains(s, "#") {
				return true
			}
		}
	}
	return false
}

func plyNumberLabel(plyIndex int, humanColor string, startFEN string) string {
	startFullmove := fullmoveFromFEN(startFEN)
	isPlayer := plyIndex%2 == 0
	if humanColor == "black" {
		if isPlayer {
			return fmt.Sprintf("%d...", startFullmove+plyIndex/2)
		}
		return fmt.Sprintf("%d.", startFullmove+plyIndex/2+1)
	}
	fullMove := startFullmove + plyIndex/2
	if isPlayer {
		return fmt.Sprintf("%d.", fullMove)
	}
	return fmt.Sprintf("%d...", fullMove)
}

func fullmoveFromFEN(fen string) int {
	fields := strings.Fields(fen)
	if len(fields) < 6 {
		return 1
	}
	n, err := strconv.Atoi(fields[len(fields)-1])
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func pieceName(symbol string) string {
	if len(symbol) == 0 {
		return "piece"
	}
	switch symbol {
	case "Q", "q":
		return "queen"
	case "R", "r":
		return "rook"
	case "B", "b":
		return "bishop"
	case "N", "n":
		return "knight"
	case "P", "p":
		return "pawn"
	case "K", "k":
		return "king"
	default:
		return "piece"
	}
}

func colorNameForPiece(symbol string) string {
	if len(symbol) == 0 {
		return "They"
	}
	if symbol[0] >= 'a' && symbol[0] <= 'z' {
		return "Black"
	}
	return "White"
}
