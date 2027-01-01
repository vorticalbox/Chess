package coachsession

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/movetree"
	"github.com/vorticalbox/chess/internal/plancheck"
)

// ExportPGN returns nested PGN text for the mainline, forks, and saved plans.
func (s *ChessCoachSession) ExportPGN() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exportPGNUnlocked(), nil
}

func (s *ChessCoachSession) exportPGNUnlocked() string {
	if s.loaded == nil {
		return ""
	}
	activeID := s.loaded.Game.ActiveBranchID
	if activeID == "" {
		activeID = coachstore.MainBranchID
	}
	branches := cloneSlice(s.loaded.Branches)
	for i := range branches {
		if branches[i].ID != activeID {
			continue
		}
		if activeID == coachstore.MainBranchID {
			branches[i].HistoryJSON = encodeHistoryJSON(s.history)
			branches[i].RootMovesUCIJSON = "[]"
		} else {
			forkPly := int(branches[i].ForkPly)
			if forkPly > len(s.history) {
				forkPly = len(s.history)
			}
			branches[i].HistoryJSON = encodeHistoryJSON(s.history[forkPly:])
		}
	}
	start := s.gameStartFEN()
	tree := movetree.NewMoveTree(start)
	mtBranches := make([]movetree.Branch, 0, len(branches))
	for _, row := range branches {
		b, err := movetree.BranchFromStore(row)
		if err != nil {
			return ""
		}
		mtBranches = append(mtBranches, b)
	}
	if err := tree.LoadBranches(mtBranches, coachstore.MainBranchID); err != nil {
		return ""
	}
	for _, plan := range s.loaded.Plans {
		sans, note, summary := planPGNFields(&plan)
		tree.AddPlan(movetree.PlanAnchor{
			ID:       plan.ID,
			BranchID: chatBranchID(plan.BranchID),
			PlyIndex: int(plan.PlyIndex),
			StartFEN: plan.StartFEN,
			MovesSAN: sans,
			Note:     note,
			Summary:  summary,
		})
	}
	white, black := pgnPlayerNames(s.humanColor)
	result := "*"
	if s.loaded.Game.Result != nil && *s.loaded.Game.Result != "" {
		result = *s.loaded.Game.Result
	}
	text, err := tree.ExportNestedPGN(movetree.ExportNestedPGNOptions{
		White:  white,
		Black:  black,
		Result: result,
	})
	if err != nil {
		return ""
	}
	return text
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

// legacy helper retained for older tests that build a single-line export manually.
func exportPGNFromHistory(startFEN string, history []string, human chess.Color, result *string) string {
	game, err := buildChessGame(startFEN, history)
	if err != nil {
		return ""
	}
	white, black := pgnPlayerNames(human)
	res := "*"
	if result != nil && *result != "" {
		res = *result
	}
	game.SetTag("Event", "Chess Coach")
	game.SetTag("Site", "Local")
	game.SetTag("White", white)
	game.SetTag("Black", black)
	game.SetTag("Result", res)
	var buf bytes.Buffer
	_ = game.WritePGN(&buf)
	return strings.TrimSpace(buf.String()) + "\n"
}