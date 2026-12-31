package engine

import (
	"fmt"
	"sort"

	"github.com/corentings/chess/v3"
)

// Attackers returns algebraic squares of color pieces that attack square.
// Attacks follow piece movement and occupancy, independent of pins and turn.
// The caller position is never mutated.
func Attackers(pos *chess.Position, square string, color chess.Color) ([]string, error) {
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	target, err := chess.ParseSquare(square)
	if err != nil {
		return nil, err
	}
	return attackersOn(clone.Board(), target, color), nil
}

// IsHanging reports whether the piece on square is attacked by the opponent
// and has no defender. Empty squares and kings are not hanging. The caller
// position is never mutated.
func IsHanging(pos *chess.Position, square string) (bool, error) {
	clone, err := clonePosition(pos)
	if err != nil {
		return false, err
	}
	target, err := chess.ParseSquare(square)
	if err != nil {
		return false, err
	}
	board := clone.Board()
	piece := board.Piece(target)
	if piece == chess.NoPiece || piece.Type() == chess.King {
		return false, nil
	}
	enemy := piece.Color().Other()
	if len(attackersOn(board, target, enemy)) == 0 {
		return false, nil
	}
	return len(attackersOn(board, target, piece.Color())) == 0, nil
}

// LastMoveTargets applies uciMove on a copy of pos (the position before the
// move) and returns squares newly attacked by the side that moved. The caller
// position is never mutated.
func LastMoveTargets(pos *chess.Position, uciMove string) ([]string, error) {
	clone, err := clonePosition(pos)
	if err != nil {
		return nil, err
	}
	move, err := chess.UCI().Decode(clone, uciMove)
	if err != nil {
		return nil, fmt.Errorf("last move %q: %w", uciMove, err)
	}
	mover := clone.Turn()
	before := attackedSquares(clone.Board(), mover)
	next := clone.Update(move)
	after := attackedSquares(next.Board(), mover)

	var out []string
	for sq := range after {
		if _, seen := before[sq]; !seen {
			out = append(out, sq)
		}
	}
	sort.Strings(out)
	return out, nil
}

// ValidatePosition checks king-count / FEN legality and rejects positions in
// which the side not to move is in check. The caller position is never mutated.
func ValidatePosition(pos *chess.Position) error {
	clone, err := clonePosition(pos)
	if err != nil {
		return err
	}
	flipped := clone.Update(chess.NewNullMove())
	if flipped.IsCheck() {
		return fmt.Errorf("invalid position: side not to move is in check")
	}
	return nil
}

func attackersOn(board *chess.Board, target chess.Square, color chess.Color) []string {
	if board == nil {
		return nil
	}
	var out []string
	for sq := range board.Color(color).Squares() {
		if board.AttacksFrom(sq).Intersects(chess.NewBitboardFromSquares(target)) {
			out = append(out, sq.String())
		}
	}
	sort.Strings(out)
	return out
}

func attackedSquares(board *chess.Board, color chess.Color) map[string]struct{} {
	out := make(map[string]struct{})
	if board == nil {
		return out
	}
	for sq := range board.Color(color).Squares() {
		for attacked := range board.AttacksFrom(sq).Squares() {
			out[attacked.String()] = struct{}{}
		}
	}
	return out
}
