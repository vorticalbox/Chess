package coachuitools

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachllm"
	"github.com/vorticalbox/chess/internal/engine"
)

// ValidateToolCalls parses provider tool calls against pos without mutating pos.
func ValidateToolCalls(pos *chess.Position, calls []coachllm.ToolCall, log *slog.Logger) []UIAction {
	if pos == nil || len(calls) == 0 {
		return nil
	}
	var out []UIAction
	for _, call := range calls {
		action, err := validateOne(pos, call)
		if err != nil {
			if log != nil {
				log.Warn("coach ui tool validation failed",
					"tool", call.Name,
					"error", err.Error(),
				)
			}
			continue
		}
		if action != nil {
			out = append(out, action)
		}
	}
	return out
}

func validateOne(pos *chess.Position, call coachllm.ToolCall) (UIAction, error) {
	switch call.Name {
	case ToolHighlightSquares:
		return validateHighlightSquares(call.Arguments)
	case ToolDrawArrows:
		return validateDrawArrows(call.Arguments)
	case ToolShowLine:
		return validateShowLine(pos, call.Arguments)
	case ToolOpenFork:
		return validateOpenFork(pos, call.Arguments)
	default:
		return nil, fmt.Errorf("unknown tool %q", call.Name)
	}
}

func validateHighlightSquares(args json.RawMessage) (UIAction, error) {
	var raw struct {
		Squares []string `json:"squares"`
		Role    string   `json:"role"`
	}
	if err := json.Unmarshal(args, &raw); err != nil {
		return nil, err
	}
	if len(raw.Squares) == 0 {
		return nil, fmt.Errorf("squares required")
	}
	if len(raw.Squares) > MaxHighlightSquares {
		return nil, fmt.Errorf("at most %d squares", MaxHighlightSquares)
	}
	squares := make([]string, 0, len(raw.Squares))
	for _, sq := range raw.Squares {
		norm, err := normalizeSquare(sq)
		if err != nil {
			return nil, err
		}
		squares = append(squares, norm)
	}
	return HighlightSquaresAction{
		Type:    TypeHighlightSquares,
		Squares: squares,
		Role:    strings.TrimSpace(raw.Role),
	}, nil
}

func validateDrawArrows(args json.RawMessage) (UIAction, error) {
	var raw struct {
		Arrows []Arrow `json:"arrows"`
	}
	if err := json.Unmarshal(args, &raw); err != nil {
		return nil, err
	}
	if len(raw.Arrows) == 0 {
		return nil, fmt.Errorf("arrows required")
	}
	if len(raw.Arrows) > MaxArrows {
		return nil, fmt.Errorf("at most %d arrows", MaxArrows)
	}
	arrows := make([]Arrow, 0, len(raw.Arrows))
	for _, a := range raw.Arrows {
		from, err := normalizeSquare(a.From)
		if err != nil {
			return nil, fmt.Errorf("arrow from: %w", err)
		}
		to, err := normalizeSquare(a.To)
		if err != nil {
			return nil, fmt.Errorf("arrow to: %w", err)
		}
		if from == to {
			return nil, fmt.Errorf("arrow from and to must differ")
		}
		arrows = append(arrows, Arrow{From: from, To: to, Role: strings.TrimSpace(a.Role)})
	}
	return DrawArrowsAction{Type: TypeDrawArrows, Arrows: arrows}, nil
}

func validateShowLine(pos *chess.Position, args json.RawMessage) (UIAction, error) {
	var raw struct {
		Moves []string `json:"moves"`
		Label string   `json:"label"`
	}
	if err := json.Unmarshal(args, &raw); err != nil {
		return nil, err
	}
	if len(raw.Moves) == 0 {
		return nil, fmt.Errorf("moves required")
	}
	if len(raw.Moves) > MaxShowLinePlies {
		return nil, fmt.Errorf("at most %d plies", MaxShowLinePlies)
	}
	moves := make([]string, 0, len(raw.Moves))
	uciLine := make([]string, 0, len(raw.Moves))
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	sanCodec := chess.SAN()
	uciCodec := chess.UCI()
	for i, tok := range raw.Moves {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			return nil, fmt.Errorf("empty move at %d", i)
		}
		move, err := sanCodec.Decode(clone, tok)
		if err != nil || !clone.IsLegal(move) {
			return nil, fmt.Errorf("illegal show_line move %q at ply %d", tok, i)
		}
		uci, err := uciCodec.Encode(clone, move)
		if err != nil {
			return nil, fmt.Errorf("encode move %q: %w", tok, err)
		}
		moves = append(moves, tok)
		uciLine = append(uciLine, uci)
		clone = clone.Update(move)
	}
	frames, err := engine.LineFrames(pos, uciLine)
	if err != nil {
		return nil, fmt.Errorf("line frames: %w", err)
	}
	return ShowLineAction{
		Type:   TypeShowLine,
		Moves:  moves,
		Label:  strings.TrimSpace(raw.Label),
		Frames: frames,
	}, nil
}

func validateOpenFork(pos *chess.Position, args json.RawMessage) (UIAction, error) {
	var raw struct {
		Label     string   `json:"label"`
		SeedMoves []string `json:"seed_moves"`
	}
	if err := json.Unmarshal(args, &raw); err != nil {
		return nil, err
	}
	label := strings.TrimSpace(raw.Label)
	if label == "" {
		return nil, fmt.Errorf("label required")
	}
	if len(raw.SeedMoves) > MaxOpenForkSeeds {
		return nil, fmt.Errorf("at most %d seed moves", MaxOpenForkSeeds)
	}
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	sanCodec := chess.SAN()
	uciCodec := chess.UCI()
	sanOut := make([]string, 0, len(raw.SeedMoves))
	uciOut := make([]string, 0, len(raw.SeedMoves))
	for i, tok := range raw.SeedMoves {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			return nil, fmt.Errorf("empty seed at %d", i)
		}
		move, err := sanCodec.Decode(clone, tok)
		if err != nil || !clone.IsLegal(move) {
			return nil, fmt.Errorf("illegal seed move %q", tok)
		}
		uci, err := uciCodec.Encode(clone, move)
		if err != nil {
			return nil, fmt.Errorf("encode seed %q: %w", tok, err)
		}
		sanText, err := sanCodec.Encode(clone, move)
		if err != nil {
			return nil, fmt.Errorf("san seed %q: %w", tok, err)
		}
		sanOut = append(sanOut, sanText)
		uciOut = append(uciOut, uci)
		clone = clone.Update(move)
	}
	return OpenForkAction{
		Type:      TypeOpenFork,
		Label:     label,
		SeedMoves: sanOut,
		SeedUCI:   uciOut,
	}, nil
}

func normalizeSquare(sq string) (string, error) {
	sq = strings.ToLower(strings.TrimSpace(sq))
	if sq == "" {
		return "", fmt.Errorf("empty square")
	}
	if len(sq) != 2 {
		return "", fmt.Errorf("invalid square %q", sq)
	}
	file, rank := sq[0], sq[1]
	if file < 'a' || file > 'h' || rank < '1' || rank > '8' {
		return "", fmt.Errorf("invalid square %q", sq)
	}
	return sq, nil
}

func clonePosition(pos *chess.Position) (*chess.Position, error) {
	if pos == nil {
		return nil, fmt.Errorf("position is required")
	}
	return chess.ParseFEN(pos.FEN())
}