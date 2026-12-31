package engine

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
)

func TestStockfishAnalysisEngineDefaultNodes(t *testing.T) {
	recorder := &analysisFishRecorder{}
	engine := newTestAnalysisEngineWithRecorder(t, recorder)
	ctx := context.Background()
	pos := chess.StartingPosition()
	move := mustLegalMove(t, pos, "e2e4")

	if _, err := engine.TopMoves(ctx, pos, 1, 0); err != nil {
		t.Fatalf("TopMoves nodes 0: %v", err)
	}
	if _, err := engine.EvaluateMove(ctx, pos, &move, -5); err != nil {
		t.Fatalf("EvaluateMove nodes -5: %v", err)
	}
	if _, err := engine.EvaluateBoard(ctx, pos, 0); err != nil {
		t.Fatalf("EvaluateBoard nodes 0: %v", err)
	}
	if _, err := engine.NullMoveThreat(ctx, pos, 0); err != nil {
		t.Fatalf("NullMoveThreat nodes 0: %v", err)
	}

	got := goNodeBudgets(recorder.commands())
	want := []int{
		DefaultAnalysisNodes,
		DefaultAnalysisNodes,
		DefaultAnalysisNodes,
		DefaultNullMoveNodes,
	}
	if len(got) != len(want) {
		t.Fatalf("go nodes commands = %v, want %v (all=%v)", got, want, recorder.commands())
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("go nodes[%d] = %d, want %d (all=%v)", i, got[i], want[i], got)
		}
	}
}

func TestStockfishAnalysisEnginePositiveNodesOverrideDefaults(t *testing.T) {
	recorder := &analysisFishRecorder{}
	engine := newTestAnalysisEngineWithRecorder(t, recorder)
	ctx := context.Background()
	pos := chess.StartingPosition()
	move := mustLegalMove(t, pos, "e2e4")

	if _, err := engine.TopMoves(ctx, pos, 1, 1234); err != nil {
		t.Fatalf("TopMoves: %v", err)
	}
	if _, err := engine.EvaluateMove(ctx, pos, &move, 2222); err != nil {
		t.Fatalf("EvaluateMove: %v", err)
	}
	if _, err := engine.EvaluateBoard(ctx, pos, 3333); err != nil {
		t.Fatalf("EvaluateBoard: %v", err)
	}
	if _, err := engine.NullMoveThreat(ctx, pos, 4444); err != nil {
		t.Fatalf("NullMoveThreat: %v", err)
	}

	got := goNodeBudgets(recorder.commands())
	want := []int{1234, 2222, 3333, 4444}
	if len(got) != len(want) {
		t.Fatalf("go nodes commands = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("go nodes[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func goNodeBudgets(cmds []string) []int {
	var out []int
	for _, cmd := range cmds {
		fields := strings.Fields(cmd)
		if len(fields) == 0 || fields[0] != "go" {
			continue
		}
		for i, field := range fields {
			if field == "nodes" && i+1 < len(fields) {
				n, err := strconv.Atoi(fields[i+1])
				if err == nil {
					out = append(out, n)
				}
			}
		}
	}
	return out
}
