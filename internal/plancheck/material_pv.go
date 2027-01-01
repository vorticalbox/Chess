package plancheck

import (
	"fmt"

	"github.com/corentings/chess/v3"
)

const (
	pawnValue   = 1
	knightValue = 3
	bishopValue = 3
	rookValue   = 5
	queenValue  = 9
)

// netMaterialFromPV sums piece-value swings for human along the forcing prefix
// of pvMoves starting from pos (the first move in pvMoves is applied on pos).
func netMaterialFromPV(pos *chess.Position, human chess.Color, pvMoves []string) (int, error) {
	if len(pvMoves) == 0 {
		return 0, nil
	}
	clone, err := chess.ParseFEN(pos.FEN())
	if err != nil {
		return 0, err
	}
	codec := chess.UCI()
	delta := 0
	for _, uci := range pvMoves {
		move, err := codec.Decode(clone, uci)
		if err != nil {
			return 0, fmt.Errorf("net material PV %q: %w", uci, err)
		}
		captured := clone.Board().Piece(move.To())
		clone = clone.Update(move)
		if captured == chess.NoPiece {
			if move.Promotion() == chess.NoPieceType {
				break
			}
		}
		delta += materialSwing(human, clone.Turn(), move, captured)
	}
	return delta, nil
}

func materialSwing(human chess.Color, mover chess.Color, move chess.Move, captured chess.Piece) int {
	delta := 0
	if captured != chess.NoPiece {
		delta += pieceValueForHuman(human, captured)
	}
	if move.Promotion() != chess.NoPieceType {
		delta += promotionGain(human, mover, move.Promotion())
	}
	return delta
}

func pieceValueForHuman(human chess.Color, piece chess.Piece) int {
	val := pieceTypeValue(piece.Type())
	if piece.Color() == human {
		return -val
	}
	return val
}

func promotionGain(human chess.Color, mover chess.Color, promoted chess.PieceType) int {
	val := pieceTypeValue(promoted)
	if mover == human {
		return val - pawnValue
	}
	return pawnValue - val
}

func pieceTypeValue(pt chess.PieceType) int {
	switch pt {
	case chess.Pawn:
		return pawnValue
	case chess.Knight:
		return knightValue
	case chess.Bishop:
		return bishopValue
	case chess.Rook:
		return rookValue
	case chess.Queen:
		return queenValue
	default:
		return 0
	}
}
