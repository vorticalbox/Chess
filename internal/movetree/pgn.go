package movetree

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// ExportNestedPGNOptions configures PGN header tags for export.
type ExportNestedPGNOptions struct {
	White  string
	Black  string
	Result string
}

// ExportNestedPGN serializes the mainline, all fork variations, and plan anchors.
func (t *MoveTree) ExportNestedPGN(opts ExportNestedPGNOptions) (string, error) {
	mainFull, err := t.FullHistory(MainBranchID)
	if err != nil {
		return "", err
	}
	game, err := buildChessGame(t.StartFEN, mainFull)
	if err != nil {
		return "", err
	}
	tree := game.MoveTree()
	if tree == nil {
		return "", fmt.Errorf("movetree: empty move tree")
	}
	index := newBranchNodeIndex(tree)
	if err := t.attachForkVariations(tree, index); err != nil {
		return "", err
	}
	t.attachPlanVariations(game, tree, index, mainFull)

	white, black := opts.White, opts.Black
	if white == "" {
		white = "White"
	}
	if black == "" {
		black = "Black"
	}
	result := opts.Result
	if result == "" {
		result = "*"
	}
	game.SetTag("Event", "Chess Coach")
	game.SetTag("Site", "Local")
	game.SetTag("White", white)
	game.SetTag("Black", black)
	game.SetTag("Result", result)

	var buf bytes.Buffer
	if err := game.WritePGN(&buf); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()) + "\n", nil
}

type branchNodeIndex struct {
	byBranch map[string]map[int]*chess.MoveNode
}

func newBranchNodeIndex(tree *chess.MoveTree) *branchNodeIndex {
	idx := &branchNodeIndex{byBranch: make(map[string]map[int]*chess.MoveNode)}
	mainNodes := map[int]*chess.MoveNode{0: tree.Root()}
	main := tree.MainLine()
	for i, node := range main {
		mainNodes[i+1] = node
	}
	idx.byBranch[MainBranchID] = mainNodes
	return idx
}

func (idx *branchNodeIndex) nodeAt(branchID string, ply int) *chess.MoveNode {
	nodes := idx.byBranch[branchID]
	if nodes == nil {
		return nil
	}
	return nodes[ply]
}

func (idx *branchNodeIndex) recordLine(branchID string, startPly int, nodes []*chess.MoveNode) {
	if idx.byBranch[branchID] == nil {
		idx.byBranch[branchID] = make(map[int]*chess.MoveNode)
	}
	for i, node := range nodes {
		idx.byBranch[branchID][startPly+i+1] = node
	}
}

func (t *MoveTree) attachForkVariations(tree *chess.MoveTree, index *branchNodeIndex) error {
	forks := t.Forks()
	// Parents before children.
	for i := 0; i < len(forks); i++ {
		for j := i + 1; j < len(forks); j++ {
			if forkDepth(forks[j].ID, t.branches) < forkDepth(forks[i].ID, t.branches) {
				forks[i], forks[j] = forks[j], forks[i]
			}
		}
	}
	codec := chess.UCI()
	for _, fork := range forks {
		parent := index.nodeAt(fork.ParentBranchID, fork.ForkPly)
		if parent == nil {
			return fmt.Errorf("movetree: fork %s parent anchor missing", fork.ID)
		}
		full, err := t.FullHistory(fork.ID)
		if err != nil {
			return err
		}
		if fork.ForkPly > len(full) {
			return ErrInvalidForkPly
		}
		post := full[fork.ForkPly:]
		pos := parent.Position()
		if pos == nil {
			return fmt.Errorf("movetree: fork %s parent position missing", fork.ID)
		}
		var line []*chess.MoveNode
		currentParent := parent
		forkLabelAttached := false
		allSharedWithParent := true
		for i, uci := range post {
			move, err := codec.Decode(pos, uci)
			if err != nil {
				return fmt.Errorf("fork %s ply %d: %w", fork.ID, i+1, err)
			}
			if cont, ok := matchingMainContinuation(currentParent, pos, move, codec); ok {
				line = append(line, cont)
				currentParent = cont
				pos = pos.Update(move)
				continue
			}
			allSharedWithParent = false
			node, err := tree.AddVariation(currentParent, move)
			if err != nil {
				return fmt.Errorf("fork %s ply %d: %w", fork.ID, i+1, err)
			}
			if !forkLabelAttached && fork.Label != "" {
				node.AddComment(sanitizePGNComment(fork.Label))
				forkLabelAttached = true
			}
			line = append(line, node)
			currentParent = node
			pos = pos.Update(move)
		}
		if allSharedWithParent && !forkLabelAttached && fork.Label != "" && len(line) > 0 {
			line[len(line)-1].AddComment(sanitizePGNComment(fork.Label))
		}
		index.recordLine(fork.ID, fork.ForkPly, line)
	}
	return nil
}

// matchingMainContinuation reports whether the parent's mainline continuation
// equals move. When true, the fork should reuse that node instead of AddVariation.
func matchingMainContinuation(parent *chess.MoveNode, pos *chess.Position, move chess.Move, codec chess.MoveTextCodec) (*chess.MoveNode, bool) {
	if parent == nil || pos == nil {
		return nil, false
	}
	cont := parent.MainContinuation()
	if cont == nil {
		return nil, false
	}
	contUCI, err := codec.Encode(pos, cont.Move())
	if err != nil {
		return nil, false
	}
	forkUCI, err := codec.Encode(pos, move)
	if err != nil {
		return nil, false
	}
	if contUCI != forkUCI {
		return nil, false
	}
	return cont, true
}

func forkDepth(id string, branches map[string]*Branch) int {
	d := 0
	for {
		br := branches[id]
		if br == nil || br.ParentBranchID == "" {
			return d
		}
		d++
		id = br.ParentBranchID
	}
}

func (t *MoveTree) attachPlanVariations(game *chess.Game, tree *chess.MoveTree, index *branchNodeIndex, mainFull []string) {
	if len(t.plans) == 0 {
		return
	}
	sanEnc := chess.SAN()
	for _, plan := range t.plans {
		branchID := plan.BranchID
		if branchID == "" {
			branchID = MainBranchID
		}
		full, err := t.FullHistory(branchID)
		if err != nil {
			continue
		}
		historyLen := len(full)
		sans := plan.MovesSAN
		if len(sans) == 0 {
			continue
		}
		if plan.PlyIndex == historyLen {
			leaf := index.nodeAt(branchID, historyLen)
			if leaf == nil {
				leaf = tree.Root()
			}
			lineText := formatPlannedLineSAN(plan.PlyIndex, plan.StartFEN, sans, t.StartFEN)
			comment := fmt.Sprintf(" Planned line: %s | Note: %s | Verdict: %s ",
				sanitizePGNComment(lineText),
				sanitizePGNComment(plan.Note),
				sanitizePGNComment(plan.Summary),
			)
			leaf.AddComment(strings.TrimSpace(comment))
			continue
		}
		if plan.PlyIndex > historyLen {
			continue
		}
		parent := index.nodeAt(branchID, plan.PlyIndex)
		if parent == nil {
			continue
		}
		anchorFEN := plan.StartFEN
		if anchorFEN == "" {
			anchorFEN = t.StartFEN
		}
		pos, err := chess.ParseFEN(anchorFEN)
		if err != nil {
			continue
		}
		var firstVar *chess.MoveNode
		currentParent := parent
		for _, sanText := range sans {
			move, err := sanEnc.Decode(pos, sanText)
			if err != nil {
				firstVar = nil
				break
			}
			node, err := tree.AddVariation(currentParent, move)
			if err != nil {
				firstVar = nil
				break
			}
			if firstVar == nil {
				firstVar = node
			}
			currentParent = node
			pos = pos.Update(move)
		}
		if firstVar == nil {
			continue
		}
		comment := fmt.Sprintf(" Note: %s | Verdict: %s ",
			sanitizePGNComment(plan.Note),
			sanitizePGNComment(plan.Summary),
		)
		firstVar.AddComment(strings.TrimSpace(comment))
	}
	_ = game
	_ = mainFull
}

func sanitizePGNComment(text string) string {
	text = strings.ReplaceAll(text, "{", "")
	text = strings.ReplaceAll(text, "}", "")
	return strings.TrimSpace(text)
}

func formatPlannedLineSAN(anchorPly int, startFEN string, sans []string, gameStart string) string {
	if len(sans) == 0 {
		return ""
	}
	fen := startFEN
	if fen == "" {
		fen = gameStart
	}
	if fen == "" {
		fen = coachstore.StandardStartFEN
	}
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return strings.Join(sans, " ")
	}
	sanEnc := chess.SAN()
	ply := anchorPly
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