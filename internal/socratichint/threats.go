package socratichint

import (
	"context"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/engine"
)

// ExtractThreatFacts reads last-move attacks, hanging player pieces, and a
// check-safe null-move threat search. startFEN may be empty to infer from
// moveHistory and pos when possible.
func ExtractThreatFacts(ctx context.Context, analysis engine.AnalysisEngine, pos *chess.Position, moveHistory []string) (ThreatFacts, error) {
	return extractThreatFacts(ctx, analysis, "", pos, moveHistory)
}

func extractThreatFacts(ctx context.Context, analysis engine.AnalysisEngine, startFEN string, pos *chess.Position, moveHistory []string) (ThreatFacts, error) {
	if pos == nil {
		return ThreatFacts{}, errNilPosition
	}
	if analysis == nil {
		return ThreatFacts{}, errNilAnalysis
	}
	out := ThreatFacts{}
	player := pos.Turn()

	before, lastUCI, err := positionBeforeLast(startFEN, pos, moveHistory)
	if err != nil {
		return ThreatFacts{}, err
	}
	if before != nil && lastUCI != "" {
		out.LastMoveUCI = lastUCI
		targets, err := engine.LastMoveTargets(before, lastUCI)
		if err == nil {
			out.LastMoveTargets = targets
		}
	}

	hanging, err := findHangingPieces(pos, player)
	if err != nil {
		return ThreatFacts{}, err
	}
	out.Hanging = hanging

	if !pos.IsCheck() {
		line, err := analysis.NullMoveThreat(ctx, pos, nullMoveThreatNodes)
		if err != nil {
			return ThreatFacts{}, err
		}
		if line != nil {
			out.NullMoveLine = line
			if len(line.PV) > 0 {
				out.NullMovePVUCI = line.PV[0]
			}
		}
	}
	return out, nil
}

func findHangingPieces(pos *chess.Position, player chess.Color) ([]HangingPiece, error) {
	clone, err := clonePos(pos)
	if err != nil {
		return nil, err
	}
	board := clone.Board()
	enemy := player.Other()
	var out []HangingPiece
	for sq := chess.A1; sq <= chess.H8; sq++ {
		piece := board.Piece(sq)
		if piece == chess.NoPiece || piece.Color() != player || piece.Type() == chess.King {
			continue
		}
		square := sq.String()
		attackers, err := engine.Attackers(clone, square, enemy)
		if err != nil || len(attackers) == 0 {
			continue
		}
		hanging, err := engine.IsHanging(clone, square)
		if err != nil || !hanging {
			continue
		}
		out = append(out, HangingPiece{Square: square, PieceName: pieceName(piece.Type())})
	}
	return out, nil
}

func clonePos(pos *chess.Position) (*chess.Position, error) {
	if pos == nil {
		return nil, errNilPosition
	}
	return chess.ParseFEN(pos.FEN())
}