package coachsession

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// ExportPGN returns PGN text for the active mainline.
func (s *ChessCoachSession) ExportPGN() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exportPGNUnlocked(), nil
}

func (s *ChessCoachSession) exportPGNUnlocked() string {
	branch := activeBranch(s.loaded)
	startFEN := branch.StartFEN
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	game, err := buildChessGame(startFEN, s.history)
	if err != nil {
		return ""
	}
	attachPlanVariationsToPGN(game, startFEN, s.history, branch.ID, s.loaded.Plans)
	white, black := pgnPlayerNames(s.humanColor)
	result := "*"
	if s.loaded.Game.Result != nil && *s.loaded.Game.Result != "" {
		result = *s.loaded.Game.Result
	}
	game.SetTag("Event", "Chess Coach")
	game.SetTag("Site", "Local")
	game.SetTag("White", white)
	game.SetTag("Black", black)
	game.SetTag("Result", result)
	var buf bytes.Buffer
	_ = game.WritePGN(&buf)
	return strings.TrimSpace(buf.String()) + "\n"
}

func attachPlanVariationsToPGN(game *chess.Game, startFEN string, history []string, activeBranchID string, plans []coachstore.PlanBranch) {
	if game == nil || len(plans) == 0 {
		return
	}
	branchKey := chatBranchID(activeBranchID)
	tree := game.MoveTree()
	if tree == nil {
		return
	}
	historyLen := int64(len(history))
	sanEnc := chess.SAN()

	for _, plan := range plans {
		if chatBranchID(plan.BranchID) != branchKey {
			continue
		}
		sans, note, summary := planPGNFields(&plan)
		if len(sans) == 0 && plan.PlyIndex != historyLen {
			continue
		}

		if plan.PlyIndex == historyLen {
			leaf := mainlineNodeAtPly(tree, historyLen)
			if leaf == nil {
				continue
			}
			lineText := formatPlannedLineSAN(plan.PlyIndex, plan.StartFEN, sans)
			comment := fmt.Sprintf(" Planned line: %s | Note: %s | Verdict: %s ",
				sanitizePGNComment(lineText),
				sanitizePGNComment(note),
				sanitizePGNComment(summary),
			)
			leaf.AddComment(strings.TrimSpace(comment))
			continue
		}

		if plan.PlyIndex > historyLen {
			continue
		}
		parent := mainlineNodeAtPly(tree, plan.PlyIndex)
		if parent == nil {
			continue
		}
		anchorFEN := plan.StartFEN
		if anchorFEN == "" {
			anchorFEN = startFEN
		}
		pos, err := chess.ParseFEN(anchorFEN)
		if err != nil {
			continue
		}
		var firstVar *chess.MoveNode
		for _, sanText := range sans {
			move, err := sanEnc.Decode(pos, sanText)
			if err != nil {
				firstVar = nil
				break
			}
			node, err := tree.AddVariation(parent, move)
			if err != nil {
				firstVar = nil
				break
			}
			if firstVar == nil {
				firstVar = node
			}
			parent = node
			pos = pos.Update(move)
		}
		if firstVar == nil {
			continue
		}
		comment := fmt.Sprintf(" Note: %s | Verdict: %s ",
			sanitizePGNComment(note),
			sanitizePGNComment(summary),
		)
		firstVar.AddComment(strings.TrimSpace(comment))
	}
}

func mainlineNodeAtPly(tree *chess.MoveTree, ply int64) *chess.MoveNode {
	if tree == nil {
		return nil
	}
	if ply == 0 {
		return tree.Root()
	}
	main := tree.MainLine()
	if int(ply) > len(main) {
		return nil
	}
	return main[ply-1]
}

func planPGNFields(plan *coachstore.PlanBranch) (sans []string, note, summary string) {
	note = plan.Note
	if plan.MovesSANJSON != "" {
		_ = json.Unmarshal([]byte(plan.MovesSANJSON), &sans)
	}
	if plan.ResultJSON != "" {
		var result plancheck.Result
		if err := json.Unmarshal([]byte(plan.ResultJSON), &result); err == nil {
			if summary == "" {
				summary = result.Summary
			}
			if note == "" {
				note = result.Note
			}
			if len(sans) == 0 {
				sans = make([]string, len(result.Plies))
				for i, p := range result.Plies {
					sans[i] = p.SAN
				}
			}
		}
	}
	return sans, note, summary
}

func sanitizePGNComment(text string) string {
	text = strings.ReplaceAll(text, "{", "")
	text = strings.ReplaceAll(text, "}", "")
	return strings.TrimSpace(text)
}

func formatPlannedLineSAN(anchorPly int64, startFEN string, sans []string) string {
	if len(sans) == 0 {
		return ""
	}
	fen := startFEN
	if fen == "" {
		fen = coachstore.StandardStartFEN
	}
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return strings.Join(sans, " ")
	}
	sanEnc := chess.SAN()
	ply := int(anchorPly)
	var parts []string
	for _, san := range sans {
		moveNum := ply/2 + 1
		if ply%2 == 0 {
			parts = append(parts, fmt.Sprintf("%d. %s", moveNum, san))
		} else {
			parts = append(parts, fmt.Sprintf("%d... %s", moveNum, san))
		}
		move, err := sanEnc.Decode(pos, san)
		if err != nil {
			break
		}
		pos = pos.Update(move)
		ply++
	}
	return strings.Join(parts, " ")
}

func pgnPlayerNames(human chess.Color) (white, black string) {
	if human == chess.White {
		return "Player", "Stockfish"
	}
	return "Stockfish", "Player"
}

// PGNString is a convenience alias used in tests.
func (s *ChessCoachSession) PGNString() string {
	out, _ := s.ExportPGN()
	return out
}

func parsePGNHeaders(pgn string) (map[string]string, error) {
	r := strings.NewReader(pgn)
	parsed, err := chess.ParsePGN(r)
	if err != nil {
		return nil, fmt.Errorf("parse pgn: %w", err)
	}
	return parsed.Tags(), nil
}