package coachsession

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/plancheck"
)

func TestExportPGNLeafAnchoredPlanComment(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	st, err := s.NewGame(ctx, s.Generation(), "white", "beginner")
	if err != nil {
		t.Fatalf("new game: %v", err)
	}
	check, err := s.CheckPlan(ctx, st.Generation, []string{"e2e4"}, "opening idea")
	if err != nil {
		t.Fatalf("check plan: %v", err)
	}
	pgn, err := s.ExportPGN()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
	main := parsed.MoveTree().MainLine()
	if len(main) != 0 {
		t.Fatalf("expected empty mainline, got %d moves", len(main))
	}
	root := parsed.MoveTree().Root()
	comment := root.Comments()
	if !strings.Contains(comment, "Planned line:") {
		t.Fatalf("missing planned line in root comment: %q", comment)
	}
	if !strings.Contains(comment, "opening idea") {
		t.Fatalf("missing note in comment: %q", comment)
	}
	if check.Summary != "" && !strings.Contains(comment, check.Summary) {
		t.Fatalf("missing verdict summary %q in %q", check.Summary, comment)
	}
}

func TestExportPGNMidGamePlanVariation(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	ctx := context.Background()
	if _, err := s.NewGame(ctx, s.Generation(), "white", "beginner"); err != nil {
		t.Fatalf("new game: %v", err)
	}
	res, err := s.PlayMove(ctx, s.Generation(), "e2e4")
	if err != nil {
		t.Fatalf("e4: %v", err)
	}
	gen := res.Status.Generation
	if _, err := s.CheckPlan(ctx, gen, []string{"g1f3"}, "develop"); err != nil {
		t.Fatalf("check at ply 1: %v", err)
	}
	st, err := s.Status(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(st.Plans) != 1 || st.Plans[0].PlyIndex != 2 {
		t.Fatalf("unexpected plan anchor ply=%d history=%d", st.Plans[0].PlyIndex, len(s.history))
	}
	if _, err := s.PlayMove(ctx, st.Generation, "f1c4"); err != nil {
		t.Fatalf("Bc4: %v", err)
	}
	pgn, err := s.ExportPGN()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if !strings.Contains(pgn, "(") || !strings.Contains(pgn, "Nf3") {
		t.Fatalf("expected Nf3 variation in pgn:\n%s", pgn)
	}
	if !strings.Contains(pgn, "develop") {
		t.Fatalf("expected note in pgn:\n%s", pgn)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse pgn: %v\n%s", err, pgn)
	}
	main := parsed.MoveTree().MainLine()
	if len(main) < 2 {
		t.Fatalf("mainline too short: %d", len(main))
	}
	if len(main) < 2 {
		t.Fatal("need at least e4 and e5 on mainline")
	}
	var hasNf3Var bool
	for _, child := range main[1].Continuations() {
		if strings.EqualFold(child.Move().String(), "g1f3") || strings.Contains(child.Comments(), "develop") {
			hasNf3Var = true
			break
		}
	}
	if !hasNf3Var {
		t.Fatal("position after 1...e5 missing Nf3 variation")
	}
}

func TestExportPGNVariationDoesNotAlterMainline(t *testing.T) {
	store := openTestCoachStore(t)
	s := newTestSession(t, store, coachllm.NewFakeCoachLLM())
	s.mu.Lock()
	s.history = []string{"e2e4", "e7e5", "g1f3", "b8c6"}
	result := plancheck.Result{
		StartFEN: coachstore.StandardStartFEN,
		Note:     "alt",
		Summary:  "Plan breaks at ply 2",
		Holds:    false,
		Plies: []plancheck.PlyResult{
			{SAN: "d4"},
			{SAN: "exd4"},
		},
	}
	resultJSON, _ := json.Marshal(result)
	sanJSON, _ := json.Marshal([]string{"d4", "exd4"})
	s.loaded.Plans = []coachstore.PlanBranch{{
		ID:           "plan-1",
		GameID:       s.loaded.Game.ID,
		BranchID:     coachstore.MainBranchID,
		PlyIndex:     0,
		StartFEN:     coachstore.StandardStartFEN,
		MovesSANJSON: string(sanJSON),
		Note:         "alt",
		ResultJSON:   string(resultJSON),
	}}
	gameBefore, _ := buildChessGame(coachstore.StandardStartFEN, s.history)
	wantMain := len(gameBefore.MoveTree().MainLine())
	s.mu.Unlock()

	pgn, err := s.ExportPGN()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	parsed, err := chess.ParsePGN(strings.NewReader(pgn))
	if err != nil {
		t.Fatalf("parse: %v\n%s", err, pgn)
	}
	if got := len(parsed.MoveTree().MainLine()); got != wantMain {
		t.Fatalf("mainline len %d want %d\n%s", got, wantMain, pgn)
	}
}

func TestSanitizePGNCommentStripsBraces(t *testing.T) {
	got := sanitizePGNComment("keep {bad} note")
	if strings.Contains(got, "{") || strings.Contains(got, "}") {
		t.Fatalf("braces not stripped: %q", got)
	}
	if got != "keep bad note" {
		t.Fatalf("got %q", got)
	}
}