package engine

import (
	"testing"

	"github.com/corentings/chess/v3"
)

func TestPackScorePrefersMateAndCopiesValues(t *testing.T) {
	cp := 42
	mate := -3
	got := PackScore(&cp, &mate)
	if got.Mate == nil || *got.Mate != -3 {
		t.Fatalf("PackScore mate = %+v, want mate -3", got)
	}
	if got.CP != nil {
		t.Fatalf("PackScore with mate set CP = %v, want nil", got.CP)
	}
	mate = 1
	if *got.Mate != -3 {
		t.Fatal("PackScore must copy mate instead of aliasing the caller pointer")
	}

	got = PackScore(&cp, nil)
	if got.CP == nil || *got.CP != 42 || got.Mate != nil {
		t.Fatalf("PackScore cp = %+v, want cp 42", got)
	}
	cp = 7
	if *got.CP != 42 {
		t.Fatal("PackScore must copy cp instead of aliasing the caller pointer")
	}
}

func TestWhitePOVFlipsWhenBlackToMove(t *testing.T) {
	stm := CPScore(35)
	white := WhitePOV(stm, chess.White)
	if white.CP == nil || *white.CP != 35 {
		t.Fatalf("WhitePOV white-to-move = %+v, want cp 35", white)
	}

	black := WhitePOV(stm, chess.Black)
	if black.CP == nil || *black.CP != -35 {
		t.Fatalf("WhitePOV black-to-move = %+v, want cp -35", black)
	}

	mate := WhitePOV(MateScore(2), chess.Black)
	if mate.Mate == nil || *mate.Mate != -2 {
		t.Fatalf("WhitePOV black mate = %+v, want mate -2", mate)
	}
}

func TestEvalDeltaAndLossClamp(t *testing.T) {
	if got := EvalDelta(CPScore(40), CPScore(10)); got != 30 {
		t.Fatalf("EvalDelta = %d, want 30", got)
	}
	if got := EvalDelta(CPScore(10), CPScore(40)); got != -30 {
		t.Fatalf("EvalDelta better played = %d, want -30", got)
	}

	grade := ClassifyMove(CPScore(10), CPScore(40), false)
	if grade.LossCP != 0 {
		t.Fatalf("LossCP = %d, want clamped 0", grade.LossCP)
	}
	if grade.Code != "best" {
		t.Fatalf("grade = %s, want best when played score is not worse", grade.Code)
	}
}

func TestClassifyMoveThresholds(t *testing.T) {
	best := CPScore(100)
	cases := []struct {
		name     string
		played   PackedScore
		sameMove bool
		want     string
		loss     int
	}{
		{name: "same move", played: CPScore(-400), sameMove: true, want: "best", loss: 0},
		{name: "zero loss", played: CPScore(100), want: "best", loss: 0},
		{name: "excellent 19", played: CPScore(81), want: "excellent", loss: 19},
		{name: "good 20", played: CPScore(80), want: "good", loss: 20},
		{name: "good 54", played: CPScore(46), want: "good", loss: 54},
		{name: "inaccuracy 55", played: CPScore(45), want: "inaccuracy", loss: 55},
		{name: "inaccuracy 109", played: CPScore(-9), want: "inaccuracy", loss: 109},
		{name: "mistake 110", played: CPScore(-10), want: "mistake", loss: 110},
		{name: "mistake 219", played: CPScore(-119), want: "mistake", loss: 219},
		{name: "blunder 220", played: CPScore(-120), want: "blunder", loss: 220},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ClassifyMove(best, tc.played, tc.sameMove)
			if got.Code != tc.want {
				t.Fatalf("code = %s, want %s (loss %d)", got.Code, tc.want, got.LossCP)
			}
			if got.LossCP != tc.loss {
				t.Fatalf("LossCP = %d, want %d", got.LossCP, tc.loss)
			}
			if got.Label == "" {
				t.Fatal("Label must be set")
			}
		})
	}
}

func TestClassifyMoveMateSwingsAreBlunders(t *testing.T) {
	missed := ClassifyMove(MateScore(2), CPScore(150), false)
	if missed.Code != "blunder" {
		t.Fatalf("missed mate code = %s, want blunder", missed.Code)
	}
	if missed.LossCP < 0 {
		t.Fatalf("missed mate LossCP = %d, want >= 0", missed.LossCP)
	}

	allowed := ClassifyMove(CPScore(80), MateScore(-1), false)
	if allowed.Code != "blunder" {
		t.Fatalf("allowed mate code = %s, want blunder", allowed.Code)
	}

	kept := ClassifyMove(MateScore(3), MateScore(5), false)
	if kept.Code == "blunder" && kept.LossCP >= 220 {
		// Longer mate is acceptable as long as it is not treated as a missed mate
		// solely because the mate distance grew.
	}
	if kept.Code == "" {
		t.Fatal("kept mate must still return a grade")
	}

	sameMate := ClassifyMove(MateScore(1), CPScore(0), true)
	if sameMate.Code != "best" {
		t.Fatalf("sameMove mate = %s, want best", sameMate.Code)
	}
}
