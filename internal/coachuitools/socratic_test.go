package coachuitools_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachuitools"
	"github.com/vorticalbox/chess/internal/plancoach"
	"github.com/vorticalbox/chess/internal/plancheck"
	"github.com/vorticalbox/chess/internal/socratichint"
)

const (
	c6FEN     = "r1b1k2r/ppppqppp/5n2/4N3/2Q1P3/2P5/P4PPP/RNB1K2R b KQkq - 0 11"
	pos2FEN   = "r1bqk1nr/pppp1ppp/2nb4/4p3/2B1P3/1QP2N2/P2P1PPP/RNB1K2R b KQkq - 2 6"
)

func manualC6Facts(t *testing.T) plancoach.PlanCoachFacts {
	t.Helper()
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	bestMove, err := chess.SAN().Decode(pos, "Qxe5")
	if err != nil {
		t.Fatal(err)
	}
	bestUCI, err := chess.UCI().Encode(pos, bestMove)
	if err != nil {
		t.Fatal(err)
	}
	breakPly := 0
	return plancoach.PlanCoachFacts{
		BreakPly:          0,
		BestSAN:           "Qxe5",
		BestUCI:           bestUCI,
		BestOrigin:        bestMove.From().String(),
		BestDest:          bestMove.To().String(),
		BestPiece:         "queen",
		BestIsCapture:     true,
		BestCapturedPiece: "knight",
		BestPV:            []string{"Qxe5"},
		Result: plancheck.Result{
			StartFEN: c6FEN,
			Plies: []plancheck.PlyResult{{
				PlyIndex: 0,
				SAN:      "c6",
			}},
			BreakPly: &breakPly,
		},
	}
}

func TestSocraticOpenForkDropsUnmentionedLegalSeed(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	facts := manualC6Facts(t)
	action := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Try Nc6",
		SeedMoves: []string{"Nc6"},
		SeedUCI:   []string{"b8c6"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanChat,
		PlanFacts:  &facts,
		PlayerText: "Why is c6 weak here?",
	})
	if len(out) != 0 {
		t.Fatalf("want dropped unmentioned seed, got %+v", out)
	}
}

func TestSocraticOpenForkAllowsUserMentionedNa5OrBd3(t *testing.T) {
	t.Parallel()
	playerText := `I'm torn between trying Na5 or Bd3`
	for _, seed := range []string{"Na5", "Bd3"} {
		seed := seed
		t.Run(seed, func(t *testing.T) {
			t.Parallel()
			pos, err := chess.ParseFEN(pos2FEN)
			if err != nil {
				t.Fatal(err)
			}
			action := coachuitools.OpenForkAction{
				Type:      coachuitools.TypeOpenFork,
				Label:     "Try " + seed,
				SeedMoves: []string{seed},
			}
			out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
				Mode:       coachuitools.ModePlanChat,
				PlayerText: playerText,
			})
			if len(out) != 1 {
				t.Fatalf("want mentioned seed %s kept, got %+v", seed, out)
			}
		})
	}
}

func TestSocraticNilPlanFactsOpenForkQxe5MentionGate(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	drop := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Try best",
		SeedMoves: []string{"Qxe5"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{drop}, coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanChat,
		PlanFacts:  nil,
		PlayerText: "Why is c6 tempting here?",
	})
	if len(out) != 0 {
		t.Fatalf("unmentioned Qxe5 seed should drop with nil plan facts, got %+v", out)
	}
	keep := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Explore Qxe5",
		SeedMoves: []string{"Qxe5"},
	}
	out = coachuitools.FilterSocratic(pos, []coachuitools.UIAction{keep}, coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanChat,
		PlanFacts:  nil,
		PlayerText: "What if I play Qxe5 instead?",
	})
	if len(out) != 1 {
		t.Fatalf("mentioned Qxe5 seed should survive with nil plan facts, got %+v", out)
	}
}

func TestSocraticOpenForkDropsUnmentionedHiddenBest(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	facts := manualC6Facts(t)
	action := coachuitools.OpenForkAction{
		Type:      coachuitools.TypeOpenFork,
		Label:     "Try best",
		SeedMoves: []string{"Qxe5"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanNudge,
		PlanFacts:  &facts,
		PlayerText: "c6 felt natural",
	})
	if len(out) != 0 {
		t.Fatalf("want hidden best seed dropped, got %+v", out)
	}
}

func TestSocraticStripLogsDroppedVisual(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	facts := manualC6Facts(t)
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	action := coachuitools.DrawArrowsAction{
		Type: coachuitools.TypeDrawArrows,
		Arrows: []coachuitools.Arrow{{
			From: "e7",
			To:   "e5",
		}},
	}
	_ = coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanChat,
		PlanFacts:  &facts,
		PlayerText: "why c6?",
		Logger:     log,
	})
	if !strings.Contains(buf.String(), "coach_ui_socratic_strip") {
		t.Fatalf("expected strip log, got %q", buf.String())
	}
}

func TestSocraticC6StripsQxe5ArrowAndShowLine(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	facts := manualC6Facts(t)
	ctx := coachuitools.FilterContext{
		Mode:       coachuitools.ModePlanPointer,
		PlanFacts:  &facts,
		PlayerText: "I'm considering c6",
	}
	actions := []coachuitools.UIAction{
		coachuitools.DrawArrowsAction{
			Type:   coachuitools.TypeDrawArrows,
			Arrows: []coachuitools.Arrow{{From: "e7", To: "e5"}},
		},
		coachuitools.ShowLineAction{
			Type:  coachuitools.TypeShowLine,
			Moves: []string{"Qxe5"},
		},
		coachuitools.HighlightSquaresAction{
			Type:    coachuitools.TypeHighlightSquares,
			Squares: []string{"f6"},
			Role:    "threat",
		},
	}
	out := coachuitools.FilterSocratic(pos, actions, ctx)
	if len(out) != 1 {
		t.Fatalf("want only non-leaking threat highlight, got %d actions", len(out))
	}
	hl, ok := out[0].(coachuitools.HighlightSquaresAction)
	if !ok || hl.Squares[0] != "f6" {
		t.Fatalf("unexpected survivor %+v", out[0])
	}
}

func TestSocraticHintOccupiedE5HighlightBanned(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	data := socratichint.HintData{
		DestSquares: map[string]struct{}{"e5": {}},
		Candidates: []socratichint.HintCandidate{{
			UCI:        "d8e5",
			DestSquare: "e5",
			Origin:     "e7",
		}},
	}
	action := coachuitools.HighlightSquaresAction{
		Type:    coachuitools.TypeHighlightSquares,
		Squares: []string{"e5"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:     coachuitools.ModeHint,
		HintData: &data,
	})
	if len(out) != 0 {
		t.Fatalf("occupied e5 highlight should drop, got %+v", out)
	}
}

func TestSocraticHintOriginSquareBan(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	data := socratichint.HintData{
		DestSquares: map[string]struct{}{"e5": {}},
		Candidates: []socratichint.HintCandidate{{
			DestSquare: "e5",
			Origin:     "e7",
		}},
	}
	action := coachuitools.HighlightSquaresAction{
		Type:    coachuitools.TypeHighlightSquares,
		Squares: []string{"e7"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{action}, coachuitools.FilterContext{
		Mode:     coachuitools.ModeHint,
		HintData: &data,
	})
	if len(out) != 0 {
		t.Fatalf("origin square highlight should drop, got %+v", out)
	}
}

func TestSocraticAllowAnswerShowsQxe5Line(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	facts := manualC6Facts(t)
	line := coachuitools.ShowLineAction{
		Type:  coachuitools.TypeShowLine,
		Moves: []string{"Qxe5"},
	}
	out := coachuitools.FilterSocratic(pos, []coachuitools.UIAction{line}, coachuitools.FilterContext{
		Mode:        coachuitools.ModePlanAnswer,
		AllowAnswer: true,
		PlanFacts:   &facts,
	})
	if len(out) != 1 {
		t.Fatalf("allow_answer should keep show_line, got %+v", out)
	}
}