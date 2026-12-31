package engine

import (
	"fmt"

	"github.com/corentings/chess/v3"
)

// LineFrames steps a copy of pos through legal UCI moves and returns one
// ReplayFrame per ply. The caller position is never mutated.
func LineFrames(pos *chess.Position, uciMoves []string) ([]ReplayFrame, error) {
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	if len(uciMoves) == 0 {
		return []ReplayFrame{}, nil
	}

	frames := make([]ReplayFrame, 0, len(uciMoves))
	codec := chess.UCI()
	san := chess.SAN()
	for i, uci := range uciMoves {
		move, err := codec.Decode(clone, uci)
		if err != nil {
			return nil, fmt.Errorf("line frame %d: illegal UCI %q: %w", i, uci, err)
		}
		sanText, err := san.Encode(clone, move)
		if err != nil {
			return nil, fmt.Errorf("line frame %d: SAN for %q: %w", i, uci, err)
		}
		next := clone.Update(move)
		frame := ReplayFrame{
			UCI:  codecEncode(move),
			SAN:  sanText,
			From: move.From().String(),
			To:   move.To().String(),
			FEN:  next.FEN(),
		}
		if next.IsCheck() {
			frame.CheckSquare = kingSquare(next)
		}
		frames = append(frames, frame)
		clone = next
	}
	return frames, nil
}

func codecEncode(move chess.Move) string {
	s, err := chess.UCI().Encode(nil, move)
	if err != nil {
		return move.From().String() + move.To().String()
	}
	return s
}

func kingSquare(pos *chess.Position) string {
	board := pos.Board()
	if board == nil {
		return ""
	}
	for sq := range board.Pieces(chess.King, pos.Turn()).Squares() {
		return sq.String()
	}
	return ""
}

func clonePosition(pos *chess.Position) (*chess.Position, error) {
	if pos == nil {
		return nil, fmt.Errorf("position is required")
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		return nil, fmt.Errorf("clone position: %w", err)
	}
	return clone, nil
}
