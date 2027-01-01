package movetree

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/corentings/chess/v3"
)

var uciTokenPattern = regexp.MustCompile(`^[a-h][1-8][a-h][1-8][qrbn]?$`)

// Fork creates a new branch from parentID at global plyIndex with optional seed moves.
// Seed tokens may be SAN or UCI; only legal moves are stored as UCI in the fork history.
func (t *MoveTree) Fork(parentID string, plyIndex int, label string, seedMoves []string) (*Branch, error) {
	parent := t.branches[parentID]
	if parent == nil {
		return nil, ErrInvalidBranch
	}
	if t.forkCount() >= maxForks {
		return nil, ErrForkLimit
	}
	parentFull, err := t.FullHistory(parentID)
	if err != nil {
		return nil, err
	}
	if plyIndex < 0 || plyIndex > len(parentFull) {
		return nil, ErrInvalidForkPly
	}
	root := cloneStrings(parentFull[:plyIndex])
	startFEN, err := t.FENAtPly(parentID, plyIndex)
	if err != nil {
		return nil, err
	}
	pos, err := buildPosition(t.StartFEN, root)
	if err != nil {
		return nil, err
	}
	history := make([]string, 0, len(seedMoves))
	for _, token := range seedMoves {
		uci, err := decodeSeedToUCI(pos, token)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrIllegalSeedMove, err)
		}
		history = append(history, uci)
		move, err := chess.UCI().Decode(pos, uci)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrIllegalSeedMove, err)
		}
		pos = pos.Update(move)
	}
	if label = strings.TrimSpace(label); label == "" {
		label = defaultForkLbl
	}
	id := t.allocateForkID()
	fork := &Branch{
		ID:             id,
		ParentBranchID: parentID,
		ForkPly:        plyIndex,
		Label:          label,
		StartFEN:       startFEN,
		RootMovesUCI:   root,
		HistoryUCI:     history,
	}
	t.branches[id] = fork
	t.activeID = id
	return fork, nil
}

// Switch selects branchID as the active branch.
func (t *MoveTree) Switch(branchID string) error {
	if t.branches[branchID] == nil {
		return ErrInvalidBranch
	}
	t.activeID = branchID
	return nil
}

// Delete removes branchID and every descendant fork; main cannot be deleted.
// Plan anchors on deleted branches are removed. Active branch moves to main if deleted.
func (t *MoveTree) Delete(branchID string) error {
	if branchID == MainBranchID {
		return ErrCannotDeleteMain
	}
	if t.branches[branchID] == nil {
		return ErrInvalidBranch
	}
	toDelete := t.collectDescendants(branchID)
	deleteSet := make(map[string]struct{}, len(toDelete))
	for _, id := range toDelete {
		deleteSet[id] = struct{}{}
	}
	for id := range deleteSet {
		delete(t.branches, id)
	}
	kept := t.plans[:0]
	for _, p := range t.plans {
		if _, drop := deleteSet[p.BranchID]; drop {
			continue
		}
		kept = append(kept, p)
	}
	t.plans = kept
	if _, removed := deleteSet[t.activeID]; removed {
		t.activeID = MainBranchID
	}
	return nil
}

func (t *MoveTree) collectDescendants(root string) []string {
	out := []string{root}
	for i := 0; i < len(out); i++ {
		parentID := out[i]
		for id, b := range t.branches {
			if b.ParentBranchID == parentID {
				out = append(out, id)
			}
		}
	}
	return out
}

// CollectDescendants returns root and every descendant fork id.
func (t *MoveTree) CollectDescendants(root string) []string {
	return t.collectDescendants(root)
}

// AppendMove appends a UCI move to the active branch history (main or fork).
func (t *MoveTree) AppendMove(uci string) error {
	active := t.Active()
	if active == nil {
		return ErrInvalidBranch
	}
	full, err := t.FullHistory(active.ID)
	if err != nil {
		return err
	}
	pos, err := buildPosition(t.StartFEN, full)
	if err != nil {
		return err
	}
	move, err := chess.UCI().Decode(pos, uci)
	if err != nil {
		return fmt.Errorf("movetree: illegal move: %w", err)
	}
	if _, err := chess.UCI().Encode(pos, move); err != nil {
		return fmt.Errorf("movetree: illegal move: %w", err)
	}
	if active.ID == MainBranchID {
		active.HistoryUCI = append(active.HistoryUCI, uci)
		return nil
	}
	active.HistoryUCI = append(active.HistoryUCI, uci)
	return nil
}

func decodeSeedToUCI(pos *chess.Position, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("empty move")
	}
	if uciTokenPattern.MatchString(strings.ToLower(token)) {
		token = strings.ToLower(token)
		move, err := chess.UCI().Decode(pos, token)
		if err != nil {
			return "", err
		}
		return chess.UCI().Encode(pos, move)
	}
	move, err := chess.SAN().Decode(pos, token)
	if err != nil {
		return "", err
	}
	return chess.UCI().Encode(pos, move)
}