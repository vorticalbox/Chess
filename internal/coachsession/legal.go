package coachsession

import (
	"github.com/corentings/chess/v3"
)

// LegalMoveMap builds the server-side legal move map for pos.
func LegalMoveMap(pos *chess.Position) map[string][]LegalMoveOption {
	out := make(map[string][]LegalMoveOption)
	if pos == nil {
		return out
	}
	codec := chess.UCI()
	for _, move := range pos.LegalMoves() {
		from := move.From().String()
		uci, err := codec.Encode(pos, move)
		if err != nil {
			uci = from + move.To().String()
		}
		opt := LegalMoveOption{
			To:  move.To().String(),
			UCI: uci,
		}
		if move.Promotion() != chess.NoPieceType {
			opt.Promotion = promoLetter(move.Promotion())
		}
		out[from] = append(out[from], opt)
	}
	for from, opts := range out {
		out[from] = cloneSlice(opts)
	}
	return out
}

func promoLetter(pt chess.PieceType) string {
	switch pt {
	case chess.Queen:
		return "q"
	case chess.Rook:
		return "r"
	case chess.Bishop:
		return "b"
	case chess.Knight:
		return "n"
	default:
		return ""
	}
}
