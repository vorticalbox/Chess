package engine

import (
	"testing"

	"github.com/corentings/chess/v3"
)

func TestSkipNullMoveThreatInCheck(t *testing.T) {
	pos := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	before := pos.FEN()
	if !pos.IsCheck() {
		t.Fatal("fixture must be in check")
	}

	skip, err := skipNullMoveThreat(pos)
	if err != nil {
		t.Fatalf("skipNullMoveThreat: %v", err)
	}
	if !skip {
		t.Fatal("in-check position must skip NullMoveThreat")
	}
	if pos.FEN() != before {
		t.Fatal("skipNullMoveThreat mutated caller position")
	}

	flipped, skip, err := nullMoveSearchPosition(pos)
	if err != nil {
		t.Fatalf("nullMoveSearchPosition: %v", err)
	}
	if !skip || flipped != nil {
		t.Fatalf("in-check search position skip=%v flipped=%v", skip, flipped)
	}
}

func TestSkipNullMoveThreatInvalidPostNullMove(t *testing.T) {
	// White to move while the black king is already in check. The side to
	// move is not in check, but the post-null-move position is invalid.
	pos := mustParseFEN(t, "4k3/8/8/8/8/8/4R3/4K3 w - - 0 1")
	before := pos.FEN()
	if pos.IsCheck() {
		t.Fatal("fixture side to move must not be in check")
	}
	flipped := pos.Update(chess.NewNullMove())
	parsed, err := chess.ParseFEN(flipped.FEN())
	if err != nil {
		t.Fatalf("flipped FEN should still parse: %v", err)
	}
	if !parsed.IsCheck() {
		t.Fatal("post-null-move position should leave the new side to move in check")
	}
	if err := ValidatePosition(pos); err == nil {
		t.Fatal("original position with the side not to move in check should fail ValidatePosition")
	}

	skip, err := skipNullMoveThreat(pos)
	if err != nil {
		t.Fatalf("skipNullMoveThreat: %v", err)
	}
	if !skip {
		t.Fatal("invalid post-null-move FEN must skip NullMoveThreat")
	}
	if pos.FEN() != before {
		t.Fatal("skipNullMoveThreat mutated caller position")
	}

	search, skip, err := nullMoveSearchPosition(pos)
	if err != nil {
		t.Fatalf("nullMoveSearchPosition: %v", err)
	}
	if !skip || search != nil {
		t.Fatalf("invalid flipped search skip=%v flipped=%v", skip, search)
	}
}

func TestSkipNullMoveThreatAllowsLegalSearch(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()

	skip, err := skipNullMoveThreat(pos)
	if err != nil {
		t.Fatalf("skipNullMoveThreat: %v", err)
	}
	if skip {
		t.Fatal("starting position must not skip NullMoveThreat")
	}

	flipped, skip, err := nullMoveSearchPosition(pos)
	if err != nil {
		t.Fatalf("nullMoveSearchPosition: %v", err)
	}
	if skip || flipped == nil {
		t.Fatalf("starting search skip=%v flipped=%v", skip, flipped)
	}
	if flipped.Turn() == pos.Turn() {
		t.Fatal("search position turn was not flipped")
	}
	if pos.FEN() != before {
		t.Fatal("nullMoveSearchPosition mutated caller position")
	}
	if err := ValidatePosition(flipped); err != nil {
		t.Fatalf("flipped starting position invalid: %v", err)
	}
}

func TestSkipNullMoveThreatRejectsNilPosition(t *testing.T) {
	skip, err := skipNullMoveThreat(nil)
	if err == nil {
		t.Fatal("nil position must return an error")
	}
	if skip {
		t.Fatal("nil position skip = true, want false with error")
	}
}

func TestClonePositionSnapshotDoesNotMutateCaller(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()
	clone, err := clonePosition(pos)
	if err != nil {
		t.Fatalf("clonePosition: %v", err)
	}
	if clone.FEN() != before {
		t.Fatalf("clone FEN = %s, want %s", clone.FEN(), before)
	}
	moved := clone.Update(mustLegalMove(t, clone, "e2e4"))
	if moved.FEN() == before {
		t.Fatal("clone update did not change FEN")
	}
	if pos.FEN() != before {
		t.Fatal("clonePosition snapshot mutated caller")
	}
}
