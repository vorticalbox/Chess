package movetree

import (
	"github.com/vorticalbox/chess/internal/coachstore"
)

const (
	MainBranchID    = coachstore.MainBranchID
	MainBranchLabel = coachstore.MainBranchLabel
	maxForks        = 20
	defaultForkLbl  = "Fork"
)

// Branch is one playable line in the move tree (main or fork).
type Branch struct {
	ID             string
	ParentBranchID string // empty on main
	ForkPly        int
	Label          string
	StartFEN       string
	RootMovesUCI   []string
	HistoryUCI     []string // fork-only moves after the fork point
}

// PlanAnchor is a saved plan variation point for nested PGN export.
type PlanAnchor struct {
	ID       string
	BranchID string
	PlyIndex int
	StartFEN string
	MovesSAN []string
	Note     string
	Summary  string
}

// MoveTree holds every branch, active selection, and in-memory plan anchors.
type MoveTree struct {
	StartFEN    string
	branches    map[string]*Branch
	plans       []PlanAnchor
	activeID    string
	nextForkNum int
}

// NewMoveTree creates a tree with an empty main branch at startFEN.
func NewMoveTree(startFEN string) *MoveTree {
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	t := &MoveTree{
		StartFEN:    startFEN,
		branches:    make(map[string]*Branch),
		activeID:    MainBranchID,
		nextForkNum: 1,
	}
	t.branches[MainBranchID] = &Branch{
		ID:       MainBranchID,
		Label:    MainBranchLabel,
		StartFEN: startFEN,
	}
	return t
}

// Main returns the mainline branch.
func (t *MoveTree) Main() *Branch {
	return t.branches[MainBranchID]
}

// Active returns the currently selected branch.
func (t *MoveTree) Active() *Branch {
	return t.branches[t.activeID]
}

// ActiveID returns the active branch identifier.
func (t *MoveTree) ActiveID() string {
	return t.activeID
}

// Forks returns every non-main branch in stable fork-N order.
func (t *MoveTree) Forks() []*Branch {
	out := make([]*Branch, 0, len(t.branches))
	for id, b := range t.branches {
		if id == MainBranchID {
			continue
		}
		out = append(out, b)
	}
	sortForkBranches(out)
	return out
}

// Branch returns the branch by id or nil.
func (t *MoveTree) Branch(id string) *Branch {
	return t.branches[id]
}

// Plans returns a copy of plan anchors stored on the tree.
func (t *MoveTree) Plans() []PlanAnchor {
	if len(t.plans) == 0 {
		return nil
	}
	out := make([]PlanAnchor, len(t.plans))
	copy(out, t.plans)
	return out
}

// SetMainHistory replaces the mainline UCI move list (FullHistory on main).
func (t *MoveTree) SetMainHistory(uci []string) {
	main := t.branches[MainBranchID]
	main.RootMovesUCI = nil
	main.HistoryUCI = cloneStrings(uci)
	main.StartFEN = t.StartFEN
}

// AddPlan records a plan anchor on the tree (used by tests and future persistence).
func (t *MoveTree) AddPlan(p PlanAnchor) {
	t.plans = append(t.plans, p)
}

// forkCount is the number of non-main branches.
func (t *MoveTree) forkCount() int {
	n := 0
	for id := range t.branches {
		if id != MainBranchID {
			n++
		}
	}
	return n
}

func (t *MoveTree) allocateForkID() string {
	for {
		id := formatForkID(t.nextForkNum)
		t.nextForkNum++
		if _, exists := t.branches[id]; !exists {
			return id
		}
	}
}

func formatForkID(n int) string {
	return "fork-" + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func sortForkBranches(forks []*Branch) {
	if len(forks) < 2 {
		return
	}
	for i := 0; i < len(forks); i++ {
		for j := i + 1; j < len(forks); j++ {
			if forkIDLess(forks[j].ID, forks[i].ID) {
				forks[i], forks[j] = forks[j], forks[i]
			}
		}
	}
}

func forkIDLess(a, b string) bool {
	na, oka := parseForkNum(a)
	nb, okb := parseForkNum(b)
	if oka && okb {
		return na < nb
	}
	return a < b
}

func parseForkNum(id string) (int, bool) {
	const prefix = "fork-"
	if len(id) <= len(prefix) || id[:len(prefix)] != prefix {
		return 0, false
	}
	n := 0
	for _, ch := range id[len(prefix):] {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		n = n*10 + int(ch-'0')
	}
	return n, true
}

func cloneStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}