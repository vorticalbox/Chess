package socratichint

import "github.com/corentings/chess/v3"

func pieceName(t chess.PieceType) string {
	switch t {
	case chess.King:
		return "king"
	case chess.Queen:
		return "queen"
	case chess.Rook:
		return "rook"
	case chess.Bishop:
		return "bishop"
	case chess.Knight:
		return "knight"
	case chess.Pawn:
		return "pawn"
	default:
		return "piece"
	}
}

func sideLabel(c chess.Color) string {
	if c == chess.White {
		return "White"
	}
	return "Black"
}