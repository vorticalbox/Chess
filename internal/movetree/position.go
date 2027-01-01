package movetree

import (
	"encoding/json"
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// FullHistory returns the complete UCI timeline for branchID:
// decode(root_moves_uci_json) + decode(history_json).
func (t *MoveTree) FullHistory(branchID string) ([]string, error) {
	b := t.branches[branchID]
	if b == nil {
		return nil, ErrInvalidBranch
	}
	out := make([]string, 0, len(b.RootMovesUCI)+len(b.HistoryUCI))
	out = append(out, b.RootMovesUCI...)
	out = append(out, b.HistoryUCI...)
	return out, nil
}

// FENAtPly returns the position FEN after ply plies on branchID (0 = branch start).
func (t *MoveTree) FENAtPly(branchID string, ply int) (string, error) {
	full, err := t.FullHistory(branchID)
	if err != nil {
		return "", err
	}
	if ply < 0 || ply > len(full) {
		return "", ErrInvalidForkPly
	}
	pos, err := buildPosition(t.StartFEN, full[:ply])
	if err != nil {
		return "", err
	}
	return pos.FEN(), nil
}

func buildPosition(startFEN string, uciPrefix []string) (*chess.Position, error) {
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	pos, err := chess.ParseFEN(startFEN)
	if err != nil {
		return nil, fmt.Errorf("movetree: parse start fen: %w", err)
	}
	codec := chess.UCI()
	for i, uci := range uciPrefix {
		move, err := codec.Decode(pos, uci)
		if err != nil {
			return nil, fmt.Errorf("movetree: ply %d: %w", i+1, err)
		}
		pos = pos.Update(move)
	}
	return pos, nil
}

func buildChessGame(startFEN string, history []string) (*chess.Game, error) {
	var opts []chess.GameOption
	if startFEN != "" && startFEN != coachstore.StandardStartFEN {
		opt, err := chess.FEN(startFEN)
		if err != nil {
			return nil, err
		}
		opts = append(opts, opt)
	}
	g := chess.NewGame(opts...)
	codec := chess.UCI()
	for i, uci := range history {
		if _, err := g.MoveText(uci, codec, nil); err != nil {
			return nil, fmt.Errorf("replay ply %d: %w", i+1, err)
		}
	}
	return g, nil
}

// DecodeUCIJSON parses a JSON array of UCI strings (empty → nil slice).
func DecodeUCIJSON(raw string) ([]string, error) {
	if raw == "" || raw == "null" {
		return nil, nil
	}
	var moves []string
	if err := json.Unmarshal([]byte(raw), &moves); err != nil {
		return nil, fmt.Errorf("movetree: uci json: %w", err)
	}
	return moves, nil
}

// EncodeUCIJSON returns a JSON array for uci moves ([] when empty).
func EncodeUCIJSON(moves []string) string {
	if len(moves) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(moves)
	return string(b)
}

// BranchFromStore builds an in-memory branch from a CoachStore row.
func BranchFromStore(row coachstore.GameBranch) (Branch, error) {
	root, err := DecodeUCIJSON(row.RootMovesUCIJSON)
	if err != nil {
		return Branch{}, err
	}
	hist, err := DecodeUCIJSON(row.HistoryJSON)
	if err != nil {
		return Branch{}, err
	}
	parent := ""
	if row.ParentBranchID != nil {
		parent = *row.ParentBranchID
	}
	return Branch{
		ID:             row.ID,
		ParentBranchID: parent,
		ForkPly:        int(row.ForkPly),
		Label:          row.Label,
		StartFEN:       row.StartFEN,
		RootMovesUCI:   root,
		HistoryUCI:     hist,
	}, nil
}

// ToStore converts a branch to a CoachStore game_branches row.
func (b Branch) ToStore(gameID string) coachstore.GameBranch {
	var parent *string
	if b.ParentBranchID != "" {
		p := b.ParentBranchID
		parent = &p
	}
	return coachstore.GameBranch{
		GameID:           gameID,
		ID:               b.ID,
		ParentBranchID:   parent,
		ForkPly:          int64(b.ForkPly),
		Label:            b.Label,
		StartFEN:         b.StartFEN,
		RootMovesUCIJSON: EncodeUCIJSON(b.RootMovesUCI),
		HistoryJSON:      EncodeUCIJSON(b.HistoryUCI),
	}
}

// LoadBranches replaces all branches on t (keeps StartFEN and plans).
func (t *MoveTree) LoadBranches(branches []Branch, activeID string) error {
	t.branches = make(map[string]*Branch, len(branches)+1)
	t.nextForkNum = 1
	for i := range branches {
		b := branches[i]
		cp := b
		t.branches[b.ID] = &cp
		if n, ok := parseForkNum(b.ID); ok && n >= t.nextForkNum {
			t.nextForkNum = n + 1
		}
	}
	if t.branches[MainBranchID] == nil {
		return fmt.Errorf("movetree: missing main branch")
	}
	if activeID == "" {
		activeID = MainBranchID
	}
	if t.branches[activeID] == nil {
		return ErrInvalidBranch
	}
	t.activeID = activeID
	return nil
}