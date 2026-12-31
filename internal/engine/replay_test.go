package engine

import (
	"testing"

	"github.com/corentings/chess/v3"
)

func TestLineFramesBuildsSANFENAndLeavesCallerUntouched(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()

	frames, err := LineFrames(pos, []string{"e2e4", "e7e5", "g1f3"})
	if err != nil {
		t.Fatalf("LineFrames: %v", err)
	}
	if pos.FEN() != before {
		t.Fatalf("caller FEN mutated: got %s want %s", pos.FEN(), before)
	}
	if len(frames) != 3 {
		t.Fatalf("frames = %d, want 3", len(frames))
	}

	if frames[0].UCI != "e2e4" || frames[0].SAN != "e4" || frames[0].From != "e2" || frames[0].To != "e4" {
		t.Fatalf("frame 0 = %+v", frames[0])
	}
	if frames[0].CheckSquare != "" {
		t.Fatalf("e4 should not give check, CheckSquare = %q", frames[0].CheckSquare)
	}
	if frames[0].FEN == "" || frames[0].FEN == before {
		t.Fatalf("frame 0 FEN = %q", frames[0].FEN)
	}

	if frames[2].SAN != "Nf3" || frames[2].From != "g1" || frames[2].To != "f3" {
		t.Fatalf("frame 2 = %+v", frames[2])
	}
}

func TestLineFramesSetsCheckSquare(t *testing.T) {
	pos, err := chess.ParseFEN("rnbqkbnr/ppp2ppp/8/3pp3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 0 3")
	if err != nil {
		t.Fatal(err)
	}
	before := pos.FEN()

	frames, err := LineFrames(pos, []string{"f1b5"})
	if err != nil {
		t.Fatalf("LineFrames: %v", err)
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated")
	}
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if frames[0].SAN != "Bb5+" {
		t.Fatalf("SAN = %s, want Bb5+", frames[0].SAN)
	}
	if frames[0].CheckSquare != "e8" {
		t.Fatalf("CheckSquare = %q, want e8", frames[0].CheckSquare)
	}
}

func TestLineFramesRejectsIllegalMoveWithoutMutating(t *testing.T) {
	pos := chess.StartingPosition()
	before := pos.FEN()
	_, err := LineFrames(pos, []string{"e2e5"})
	if err == nil {
		t.Fatal("expected illegal-move error")
	}
	if pos.FEN() != before {
		t.Fatal("caller position mutated after illegal line")
	}
}

func TestLineFramesEmptyLine(t *testing.T) {
	pos := chess.StartingPosition()
	frames, err := LineFrames(pos, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 0 {
		t.Fatalf("frames = %d, want 0", len(frames))
	}
}
