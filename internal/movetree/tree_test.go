package movetree_test

import (
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/movetree"
)

func TestFullHistoryMergesRootAndForkOnly(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	tree.SetMainHistory([]string{"e2e4", "e7e5", "g1f3"})
	fork, err := tree.Fork(movetree.MainBranchID, 3, "c5", []string{"c7c5"})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	full, err := tree.FullHistory(fork.ID)
	if err != nil {
		t.Fatalf("full: %v", err)
	}
	want := []string{"e2e4", "e7e5", "g1f3", "c7c5"}
	if len(full) != len(want) {
		t.Fatalf("full=%v want %v", full, want)
	}
	for i := range want {
		if full[i] != want[i] {
			t.Fatalf("full[%d]=%q want %q", i, full[i], want[i])
		}
	}
	if fork.ForkPly != 3 {
		t.Fatalf("fork_ply=%d want 3", fork.ForkPly)
	}
	if len(fork.RootMovesUCI) != 3 {
		t.Fatalf("root len=%d want 3", len(fork.RootMovesUCI))
	}
}

func TestForkPlyIndexZero(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	fork, err := tree.Fork(movetree.MainBranchID, 0, "from start", []string{"e2e4"})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if fork.ForkPly != 0 {
		t.Fatalf("fork_ply=%d", fork.ForkPly)
	}
	if len(fork.RootMovesUCI) != 0 {
		t.Fatalf("root=%v want empty", fork.RootMovesUCI)
	}
	if fork.StartFEN != coachstore.StandardStartFEN {
		t.Fatalf("start fen=%q", fork.StartFEN)
	}
	full, _ := tree.FullHistory(fork.ID)
	if len(full) != 1 || full[0] != "e2e4" {
		t.Fatalf("full=%v", full)
	}
}

func TestTwoForksFromSamePly(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	tree.SetMainHistory([]string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6"})
	a, err := tree.Fork(movetree.MainBranchID, 6, "Try Na5", []string{"b5c4"})
	if err != nil {
		t.Fatalf("fork a: %v", err)
	}
	b, err := tree.Fork(movetree.MainBranchID, 6, "Try Bd3", []string{"b5d3"})
	if err != nil {
		t.Fatalf("fork b: %v", err)
	}
	if a.ForkPly != 6 || b.ForkPly != 6 {
		t.Fatal("expected both forks at ply 6")
	}
	if len(tree.Forks()) != 2 {
		t.Fatalf("fork count=%d", len(tree.Forks()))
	}
	fullA, _ := tree.FullHistory(a.ID)
	if len(fullA) != 7 || fullA[6] != "b5c4" {
		t.Fatalf("fork a history=%v", fullA)
	}
	fullB, _ := tree.FullHistory(b.ID)
	if len(fullB) != 7 || fullB[6] != "b5d3" {
		t.Fatalf("fork b history=%v", fullB)
	}
}

func TestNestedForkFromForkPly(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	tree.SetMainHistory([]string{"e2e4", "e7e5", "g1f3", "b8c6"})
	parent, err := tree.Fork(movetree.MainBranchID, 4, "Italian", []string{"f1c4"})
	if err != nil {
		t.Fatalf("parent fork: %v", err)
	}
	if err := tree.Switch(parent.ID); err != nil {
		t.Fatal(err)
	}
	if err := tree.AppendMove("f8c5"); err != nil {
		t.Fatal(err)
	}
	child, err := tree.Fork(parent.ID, 6, "castle line", []string{"e1g1"})
	if err != nil {
		t.Fatalf("nested fork: %v", err)
	}
	if child.ParentBranchID != parent.ID {
		t.Fatalf("parent=%q", child.ParentBranchID)
	}
	if len(child.RootMovesUCI) != 6 {
		t.Fatalf("nested root len=%d want 6", len(child.RootMovesUCI))
	}
	full, _ := tree.FullHistory(child.ID)
	if len(full) != 7 || full[6] != "e1g1" {
		t.Fatalf("child full=%v", full)
	}
}

func TestSeedMoveAcceptsSANAndUCI(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	forkSAN, err := tree.Fork(movetree.MainBranchID, 0, "san", []string{"e4"})
	if err != nil {
		t.Fatalf("san seed: %v", err)
	}
	full, _ := tree.FullHistory(forkSAN.ID)
	if full[0] != "e2e4" {
		t.Fatalf("san persisted as %q", full[0])
	}
	tree2 := movetree.NewMoveTree(coachstore.StandardStartFEN)
	forkUCI, err := tree2.Fork(movetree.MainBranchID, 0, "uci", []string{"e2e4"})
	if err != nil {
		t.Fatalf("uci seed: %v", err)
	}
	full2, _ := tree2.FullHistory(forkUCI.ID)
	if full2[0] != "e2e4" {
		t.Fatalf("uci=%q", full2[0])
	}
}

func TestForkLimitTwentyFirstRejected(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	for i := 0; i < 20; i++ {
		if _, err := tree.Fork(movetree.MainBranchID, 0, "f", []string{"e2e4"}); err != nil {
			t.Fatalf("fork %d: %v", i+1, err)
		}
	}
	_, err := tree.Fork(movetree.MainBranchID, 0, "one too many", []string{"d2d4"})
	if err != movetree.ErrForkLimit {
		t.Fatalf("21st fork err=%v want ErrForkLimit", err)
	}
}

func TestCannotDeleteMain(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	if err := tree.Delete(movetree.MainBranchID); err != movetree.ErrCannotDeleteMain {
		t.Fatalf("err=%v", err)
	}
}

func TestDeleteForkRecursivelyDeletesDescendantsAndPlans(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	tree.SetMainHistory([]string{"e2e4", "e7e5", "g1f3", "b8c6"})
	forkA, err := tree.Fork(movetree.MainBranchID, 4, "A", []string{"f1c4"})
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.AppendMove("f8c5")
	child, err := tree.Fork(forkA.ID, 6, "A1", []string{"e1g1"})
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := tree.Fork(movetree.MainBranchID, 2, "B", []string{"d2d4"})
	if err != nil {
		t.Fatal(err)
	}
	tree.AddPlan(movetree.PlanAnchor{ID: "p-a", BranchID: forkA.ID, PlyIndex: 5, MovesSAN: []string{"Bc5"}, Note: "on A"})
	tree.AddPlan(movetree.PlanAnchor{ID: "p-a1", BranchID: child.ID, PlyIndex: 6, MovesSAN: []string{"O-O"}, Note: "on A1"})
	tree.AddPlan(movetree.PlanAnchor{ID: "p-b", BranchID: sibling.ID, PlyIndex: 2, MovesSAN: []string{"d4"}, Note: "on B"})
	tree.AddPlan(movetree.PlanAnchor{ID: "p-main", BranchID: movetree.MainBranchID, PlyIndex: 2, MovesSAN: []string{"Nc3"}, Note: "main"})

	if err := tree.Delete(forkA.ID); err != nil {
		t.Fatalf("delete A: %v", err)
	}
	for _, id := range []string{forkA.ID, child.ID} {
		if tree.Branch(id) != nil {
			t.Fatalf("branch %s still present", id)
		}
	}
	if tree.Branch(sibling.ID) == nil || tree.Branch(movetree.MainBranchID) == nil {
		t.Fatal("sibling or main removed")
	}
	plans := tree.Plans()
	for _, p := range plans {
		if p.BranchID == forkA.ID || p.BranchID == child.ID {
			t.Fatalf("plan %s still on deleted branch", p.ID)
		}
	}
	if len(plans) != 2 {
		t.Fatalf("plans left=%d want 2 (main + B)", len(plans))
	}
}

func TestExportNestedPGNForkSharedPrefixThenDiverge(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	main := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6", "b5a4", "g8f6"}
	tree.SetMainHistory(main)
	fork, err := tree.Fork(movetree.MainBranchID, 6, "Same then castle", []string{"b5a4", "g8f6", "e1g1"})
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	fenAfter8, err := tree.FENAtPly(fork.ID, 8)
	if err != nil {
		t.Fatalf("fen at ply 8: %v", err)
	}
	tree.AddPlan(movetree.PlanAnchor{
		ID:       "plan-castle",
		BranchID: fork.ID,
		PlyIndex: 8,
		StartFEN: fenAfter8,
		MovesSAN: []string{"d4"},
		Note:     "center break",
		Summary:  "sharp",
	})

	pgn, err := tree.ExportNestedPGN(movetree.ExportNestedPGNOptions{White: "Player", Black: "Stockfish", Result: "*"})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
	if !strings.Contains(pgn, "Same then castle") {
		t.Fatalf("missing fork label in:\n%s", pgn)
	}
	if !strings.Contains(pgn, "center break") {
		t.Fatalf("missing fork-anchored plan in:\n%s", pgn)
	}
	// Fork label must not be stamped on Ba4 in the mainline (only on the O-O variation).
	mainLine := parsed.MoveTree().MainLine()
	if len(mainLine) < 8 {
		t.Fatalf("mainline too short: %d", len(mainLine))
	}
	ba4 := mainLine[6]
	if ba4 == nil {
		t.Fatal("missing Ba4 on mainline")
	}
	if strings.Contains(ba4.Comments(), "Same then castle") {
		t.Fatalf("fork label on mainline Ba4 comment: %q\n%s", ba4.Comments(), pgn)
	}
	nf6 := mainLine[7]
	if nf6 == nil {
		t.Fatal("missing Nf6 on mainline")
	}
	var oCastles *chess.MoveNode
	for _, v := range nf6.Variations() {
		if v != nil && strings.EqualFold(v.Comments(), "Same then castle") {
			oCastles = v
			break
		}
	}
	if oCastles == nil {
		for _, c := range nf6.Continuations() {
			if c != nil && strings.Contains(c.Comments(), "Same then castle") {
				oCastles = c
				break
			}
		}
	}
	if oCastles == nil {
		t.Fatalf("expected O-O variation with fork label after Nf6; pgn:\n%s", pgn)
	}
}

func TestExportNestedPGNForkSharedPrefixWhileMainlineContinues(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	main := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6", "b5a4", "g8f6", "e1g1"}
	tree.SetMainHistory(main)
	if _, err := tree.Fork(movetree.MainBranchID, 6, "Same then d3", []string{"b5a4", "g8f6", "d2d3"}); err != nil {
		t.Fatalf("fork: %v", err)
	}

	pgn, err := tree.ExportNestedPGN(movetree.ExportNestedPGNOptions{White: "Player", Black: "Stockfish", Result: "*"})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
	mainLine := parsed.MoveTree().MainLine()
	if len(mainLine) < 9 {
		t.Fatalf("mainline too short: %d\n%s", len(mainLine), pgn)
	}
	if strings.Contains(mainLine[6].Comments(), "Same then d3") {
		t.Fatalf("fork label on mainline Ba4: %q\n%s", mainLine[6].Comments(), pgn)
	}
	nf6 := mainLine[7]
	var found bool
	for _, v := range nf6.Variations() {
		if v != nil && strings.Contains(v.Comments(), "Same then d3") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected nested d3 variation after mainline Nf6; pgn:\n%s", pgn)
	}
	if !strings.Contains(pgn, "(") {
		t.Fatalf("expected nested variation parentheses in:\n%s", pgn)
	}
}

func TestExportNestedPGNMainlineTwoForksPlanInForkA(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	main := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5", "a7a6", "b5a4", "g8f6"}
	tree.SetMainHistory(main)
	forkA, err := tree.Fork(movetree.MainBranchID, 6, "Try Na5", []string{"b5c4"})
	if err != nil {
		t.Fatalf("fork A: %v", err)
	}
	if _, err := tree.Fork(movetree.MainBranchID, 6, "Try Bd3", []string{"b5d3"}); err != nil {
		t.Fatalf("fork B: %v", err)
	}
	tree.AddPlan(movetree.PlanAnchor{
		ID:       "plan-a",
		BranchID: forkA.ID,
		PlyIndex: 7,
		StartFEN: forkA.StartFEN,
		MovesSAN: []string{"Bc4", "Nf6"},
		Note:     "tactic",
		Summary:  "Plan breaks",
	})

	pgn, err := tree.ExportNestedPGN(movetree.ExportNestedPGNOptions{White: "Player", Black: "Stockfish", Result: "*"})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
	if !strings.Contains(pgn, "Try Na5") || !strings.Contains(pgn, "Try Bd3") {
		t.Fatalf("missing fork labels in:\n%s", pgn)
	}
	if !strings.Contains(pgn, "tactic") {
		t.Fatalf("missing plan note in:\n%s", pgn)
	}
	mainLine := parsed.MoveTree().MainLine()
	if len(mainLine) < 8 {
		t.Fatalf("mainline too short: %d", len(mainLine))
	}
	anchor := mainLine[5]
	if anchor == nil || len(anchor.Variations()) < 2 {
		got := 0
		if anchor != nil {
			got = len(anchor.Variations())
		}
		t.Fatalf("expected two fork variations at ply 6, got %d on:\n%s", got, pgn)
	}
}

func TestBranchStoreRoundTrip(t *testing.T) {
	tree := movetree.NewMoveTree(coachstore.StandardStartFEN)
	tree.SetMainHistory([]string{"e2e4"})
	fork, err := tree.Fork(movetree.MainBranchID, 1, "sicilian", []string{"c7c5"})
	if err != nil {
		t.Fatal(err)
	}
	row := fork.ToStore("game-1")
	back, err := movetree.BranchFromStore(row)
	if err != nil {
		t.Fatal(err)
	}
	if back.ID != fork.ID || back.ForkPly != fork.ForkPly {
		t.Fatalf("round trip mismatch: %+v vs %+v", back, *fork)
	}
	full, _ := tree.FullHistory(back.ID)
	if len(full) != 2 || full[1] != "c7c5" {
		t.Fatalf("full=%v", full)
	}
}