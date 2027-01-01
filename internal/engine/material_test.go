package engine

import (
	"slices"
	"testing"
)

func TestMaterialSnapshotStartingPosition(t *testing.T) {
	snap, err := MaterialSnapshot("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	if snap.WhiteMaterial != 39 || snap.BlackMaterial != 39 {
		t.Fatalf("material = %d/%d, want 39/39", snap.WhiteMaterial, snap.BlackMaterial)
	}
	if snap.WhiteDelta != 0 || snap.BlackDelta != 0 {
		t.Fatalf("delta = %d/%d, want 0/0", snap.WhiteDelta, snap.BlackDelta)
	}
	if snap.WhiteCaptured == nil || snap.BlackCaptured == nil {
		t.Fatalf("captured slices should be non-nil empty, got %v / %v", snap.WhiteCaptured, snap.BlackCaptured)
	}
	if len(snap.WhiteCaptured) != 0 || len(snap.BlackCaptured) != 0 {
		t.Fatalf("captured = %v / %v, want empty", snap.WhiteCaptured, snap.BlackCaptured)
	}
}

func TestMaterialSnapshotWhiteCapturedKnightAndPawn(t *testing.T) {
	// Black is missing the b8 knight and the a7 pawn; White still has a full army.
	fen := "r1bqkbnr/1ppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	snap, err := MaterialSnapshot(fen)
	if err != nil {
		t.Fatal(err)
	}
	if !containsPiece(snap.WhiteCaptured, "N") || !containsPiece(snap.WhiteCaptured, "P") {
		t.Fatalf("WhiteCaptured = %v, want knight and pawn", snap.WhiteCaptured)
	}
	if len(snap.WhiteCaptured) != 2 {
		t.Fatalf("WhiteCaptured = %v, want exactly knight and pawn", snap.WhiteCaptured)
	}
	if snap.WhiteDelta != 4 {
		t.Fatalf("WhiteDelta = %d, want +4", snap.WhiteDelta)
	}
	if snap.BlackDelta != -4 {
		t.Fatalf("BlackDelta = %d, want -4", snap.BlackDelta)
	}
	if snap.WhiteMaterial != 39 || snap.BlackMaterial != 35 {
		t.Fatalf("material = %d/%d, want 39/35", snap.WhiteMaterial, snap.BlackMaterial)
	}
}

func TestMaterialSnapshotRejectsInvalidFEN(t *testing.T) {
	if _, err := MaterialSnapshot("not a fen"); err == nil {
		t.Fatal("expected invalid FEN error")
	}
}

func containsPiece(pieces []string, want string) bool {
	return slices.Contains(pieces, want)
}
