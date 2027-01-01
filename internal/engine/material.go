package engine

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

var startingPieceCount = map[chess.PieceType]int{
	chess.Pawn:   8,
	chess.Knight: 2,
	chess.Bishop: 2,
	chess.Rook:   2,
	chess.Queen:  1,
}

// Material is the captured-piece snapshot derived from a FEN.
// Captured lists use SAN piece letters (P, N, B, R, Q). WhiteDelta is
// WhiteMaterial - BlackMaterial.
type Material struct {
	WhiteCaptured []string
	BlackCaptured []string
	WhiteMaterial int
	BlackMaterial int
	WhiteDelta    int
	BlackDelta    int
}

// MaterialSnapshot returns captured-piece lists and material totals for fen
// using P=1, N=3, B=3, R=5, Q=9. Kings are ignored. Promotions are inferred
// from extra pieces so a promoted pawn is not listed as captured.
func MaterialSnapshot(fen string) (Material, error) {
	pos, err := chess.ParseFEN(fen)
	if err != nil {
		return Material{}, fmt.Errorf("material snapshot: %w", err)
	}
	board := pos.Board()
	whiteCounts := countPieces(board, chess.White)
	blackCounts := countPieces(board, chess.Black)

	whiteMat := materialTotal(whiteCounts)
	blackMat := materialTotal(blackCounts)
	return Material{
		WhiteCaptured: capturedBy(blackCounts),
		BlackCaptured: capturedBy(whiteCounts),
		WhiteMaterial: whiteMat,
		BlackMaterial: blackMat,
		WhiteDelta:    whiteMat - blackMat,
		BlackDelta:    blackMat - whiteMat,
	}, nil
}

func countPieces(board *chess.Board, color chess.Color) map[chess.PieceType]int {
	counts := map[chess.PieceType]int{
		chess.Pawn:   0,
		chess.Knight: 0,
		chess.Bishop: 0,
		chess.Rook:   0,
		chess.Queen:  0,
	}
	if board == nil {
		return counts
	}
	for _, pt := range []chess.PieceType{chess.Pawn, chess.Knight, chess.Bishop, chess.Rook, chess.Queen} {
		counts[pt] = board.Pieces(pt, color).Popcount()
	}
	return counts
}

func materialTotal(counts map[chess.PieceType]int) int {
	return counts[chess.Pawn]*pawnValue +
		counts[chess.Knight]*knightValue +
		counts[chess.Bishop]*bishopValue +
		counts[chess.Rook]*rookValue +
		counts[chess.Queen]*queenValue
}

func capturedBy(remaining map[chess.PieceType]int) []string {
	extras := 0
	for _, pt := range []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight} {
		if extra := remaining[pt] - startingPieceCount[pt]; extra > 0 {
			extras += extra
		}
	}

	captured := make([]string, 0)
	for _, pt := range []chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight} {
		missing := startingPieceCount[pt] - remaining[pt]
		for i := 0; i < missing; i++ {
			captured = append(captured, pieceLetter(pt))
		}
	}
	missingPawns := startingPieceCount[chess.Pawn] - remaining[chess.Pawn] - extras
	for i := 0; i < missingPawns; i++ {
		captured = append(captured, "P")
	}
	return captured
}

func pieceLetter(pt chess.PieceType) string {
	switch pt {
	case chess.Queen:
		return "Q"
	case chess.Rook:
		return "R"
	case chess.Bishop:
		return "B"
	case chess.Knight:
		return "N"
	case chess.Pawn:
		return "P"
	default:
		return ""
	}
}
