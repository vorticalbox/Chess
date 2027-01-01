package plancheck

import (
	"github.com/corentings/chess/v3"
)

func punishingFacts(
	posBeforeRefutation *chess.Position,
	refutationUCI string,
	wasLast *bool,
) (*PunishingFacts, error) {
	if refutationUCI == "" {
		return nil, nil
	}
	move, err := chess.UCI().Decode(posBeforeRefutation, refutationUCI)
	if err != nil {
		return nil, err
	}
	mover := posBeforeRefutation.Turn()
	board := posBeforeRefutation.Board()
	piece := board.Piece(move.From())
	pieceLetter := pieceSymbol(mover, piece)
	captured := board.Piece(move.To())
	capturedLetter := ""
	if captured != chess.NoPiece {
		capturedLetter = pieceSymbol(captured.Color(), captured)
	}
	after := posBeforeRefutation.Update(move)
	facts := &PunishingFacts{
		Piece:         pieceLetter,
		FromSquare:    move.From().String(),
		ToSquare:      move.To().String(),
		IsCapture:     captured != chess.NoPiece,
		CapturedPiece: capturedLetter,
		GivesCheck:    after.IsCheck(),
	}
	facts.WasLastToMove = wasLast
	return facts, nil
}

// wasLastToMovePtr is non-nil only when mainline history is present on anchor.
func wasLastToMovePtr(anchor *chess.Game, fromSquare string) *bool {
	if anchor == nil || len(anchor.Moves()) == 0 {
		return nil
	}
	to, ok := gameLastMoveToSquare(anchor)
	if !ok {
		return nil
	}
	v := to == fromSquare
	return &v
}

func pieceSymbol(color chess.Color, piece chess.Piece) string {
	if piece == chess.NoPiece {
		return ""
	}
	letter := pieceTypeSymbol(piece.Type())
	if color == chess.Black {
		return string(rune(letter + ('a' - 'A')))
	}
	return string(letter)
}

func pieceTypeSymbol(pt chess.PieceType) byte {
	switch pt {
	case chess.Queen:
		return 'Q'
	case chess.Rook:
		return 'R'
	case chess.Bishop:
		return 'B'
	case chess.Knight:
		return 'N'
	case chess.Pawn:
		return 'P'
	case chess.King:
		return 'K'
	default:
		return '?'
	}
}
