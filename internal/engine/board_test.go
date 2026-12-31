package engine

import (
	"slices"
	"testing"

	"github.com/corentings/chess/v3"
)

func TestAttackersFindsPiecesByColorWithoutMutating(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()

	white, err := Attackers(pos, "e4", chess.White)
	if err != nil {
		t.Fatal(err)
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated")
	}
	// Starting position: no piece attacks e4 yet.
	if len(white) != 0 {
		t.Fatalf("white attackers of e4 = %v, want none", white)
	}

	pos, err = chess.ParseFEN("rnbqkbnr/ppp1pppp/8/3p4/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2")
	if err != nil {
		t.Fatal(err)
	}
	before = pos.FEN()
	black, err := Attackers(pos, "e4", chess.Black)
	if err != nil {
		t.Fatal(err)
	}
	white, err = Attackers(pos, "e4", chess.White)
	if err != nil {
		t.Fatal(err)
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated")
	}
	if !slices.Contains(black, "d5") {
		t.Fatalf("black attackers of e4 = %v, want d5 pawn", black)
	}
	if slices.Contains(white, "d5") {
		t.Fatalf("white attackers of e4 = %v, should not include black pawn", white)
	}
}

func TestAttackersIncludesSlidingKnightAndKing(t *testing.T) {
	// White queen on d1, knight on c3, king on e1; black king on e8.
	pos, err := chess.ParseFEN("4k3/8/8/8/8/2N5/8/3QK3 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}

	attackers, err := Attackers(pos, "d5", chess.White)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(attackers, "d1") {
		t.Fatalf("queen should attack d5, got %v", attackers)
	}

	attackers, err = Attackers(pos, "e4", chess.White)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(attackers, "c3") {
		t.Fatalf("knight should attack e4, got %v", attackers)
	}

	attackers, err = Attackers(pos, "e2", chess.White)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(attackers, "e1") {
		t.Fatalf("king should attack e2, got %v", attackers)
	}
}

func TestIsHangingDetectsUndefendedAttackedPiece(t *testing.T) {
	// Black knight on e5 attacked by white pawn on d4, undefended.
	pos, err := chess.ParseFEN("4k3/8/8/4n3/3P4/8/8/4K3 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	before := pos.FEN()

	hanging, err := IsHanging(pos, "e5")
	if err != nil {
		t.Fatal(err)
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated")
	}
	if !hanging {
		t.Fatal("undefended knight on e5 should be hanging")
	}

	defended, err := chess.ParseFEN("4k3/8/3p4/4n3/3P4/8/8/4K3 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	hanging, err = IsHanging(defended, "e5")
	if err != nil {
		t.Fatal(err)
	}
	if hanging {
		t.Fatal("knight defended by d6 pawn should not be hanging")
	}

	empty, err := IsHanging(pos, "e4")
	if err != nil {
		t.Fatal(err)
	}
	if empty {
		t.Fatal("empty square is not hanging")
	}
}

func TestLastMoveTargetsReportsNewlyAttackedSquares(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()

	targets, err := LastMoveTargets(pos, "g1f3")
	if err != nil {
		t.Fatal(err)
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated")
	}
	if !slices.Contains(targets, "e5") || !slices.Contains(targets, "d4") {
		t.Fatalf("Nf3 newly attacked = %v, want e5 and d4", targets)
	}
	if slices.Contains(targets, "g1") {
		t.Fatalf("origin square should not be listed as attacked: %v", targets)
	}
}

func TestValidatePositionKingCountAndIllegalCheck(t *testing.T) {
	start := chess.StartingPosition()
	before := start.FEN()
	if err := ValidatePosition(start); err != nil {
		t.Fatalf("starting position: %v", err)
	}
	if start.FEN() != before {
		t.Fatal("caller position mutated")
	}

	if err := ValidatePosition(nil); err == nil {
		t.Fatal("nil position must be invalid")
	}

	if _, err := chess.ParseFEN("8/8/8/8/8/8/8/8 w - - 0 1"); err == nil {
		t.Fatal("library ParseFEN should reject a kingless board")
	}

	inCheck, err := chess.ParseFEN("4k3/8/8/8/8/8/4R3/4K3 b - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidatePosition(inCheck); err != nil {
		t.Fatalf("side to move in check is legal: %v", err)
	}

	flipped := inCheck.Update(chess.NewNullMove())
	if err := ValidatePosition(flipped); err == nil {
		t.Fatal("null-move while in check must fail ValidatePosition")
	}
	if inCheck.FEN() != "4k3/8/8/8/8/8/4R3/4K3 b - - 0 1" {
		t.Fatal("original in-check position mutated")
	}
}
