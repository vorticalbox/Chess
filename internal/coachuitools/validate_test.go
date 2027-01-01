package coachuitools_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/coachuitools"
)

func TestValidateRejectsIllegalShowLine(t *testing.T) {
	t.Parallel()
	pos, err := chess.ParseFEN(c6FEN)
	if err != nil {
		t.Fatal(err)
	}
	args, _ := json.Marshal(map[string]any{
		"moves": []string{"Qxe9"},
	})
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	out := coachuitools.ValidateToolCalls(pos, []coachllm.ToolCall{{
		Name:      coachuitools.ToolShowLine,
		Arguments: args,
	}}, log)
	if len(out) != 0 {
		t.Fatalf("illegal show_line should reject whole action, got %+v", out)
	}
	if buf.Len() == 0 {
		t.Fatal("expected validation log")
	}
}

func TestValidateHighlightCapsAndSquares(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	args, _ := json.Marshal(map[string]any{
		"squares": []string{"a1", "b2", "c3", "d4"},
		"role":    "focus",
	})
	out := coachuitools.ValidateToolCalls(pos, []coachllm.ToolCall{{
		Name:      coachuitools.ToolHighlightSquares,
		Arguments: args,
	}}, nil)
	if len(out) != 1 {
		t.Fatalf("want valid highlights, got %+v", out)
	}
	tooMany, _ := json.Marshal(map[string]any{
		"squares": []string{"a1", "b2", "c3", "d4", "e5"},
	})
	out = coachuitools.ValidateToolCalls(pos, []coachllm.ToolCall{{
		Name:      coachuitools.ToolHighlightSquares,
		Arguments: tooMany,
	}}, nil)
	if len(out) != 0 {
		t.Fatal("expected cap rejection")
	}
}

func TestValidateDrawArrowsRejectsSameSquare(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	args, _ := json.Marshal(map[string]any{
		"arrows": []map[string]string{{"from": "e7", "to": "e7"}},
	})
	out := coachuitools.ValidateToolCalls(pos, []coachllm.ToolCall{{
		Name:      coachuitools.ToolDrawArrows,
		Arguments: args,
	}}, nil)
	if len(out) != 0 {
		t.Fatal("from==to should reject")
	}
}

func TestValidateShowLineReturnsFrames(t *testing.T) {
	t.Parallel()
	pos, _ := chess.ParseFEN(c6FEN)
	args, _ := json.Marshal(map[string]any{
		"moves": []string{"c6"},
	})
	out := coachuitools.ValidateToolCalls(pos, []coachllm.ToolCall{{
		Name:      coachuitools.ToolShowLine,
		Arguments: args,
	}}, nil)
	if len(out) != 1 {
		t.Fatalf("want show_line, got %+v", out)
	}
	line, ok := out[0].(coachuitools.ShowLineAction)
	if !ok || len(line.Frames) != 1 || line.Frames[0].SAN == "" {
		t.Fatalf("missing frames %+v", out[0])
	}
}