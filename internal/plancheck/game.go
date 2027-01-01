package plancheck

import (
	"fmt"

	"github.com/corentings/chess/v3"
)

// NewGameFromFENHistory rebuilds a game on a copy so callers can keep history
// for last-move detection without mutating the original.
func NewGameFromFENHistory(startFEN string, history []string) (*chess.Game, error) {
	var opts []chess.GameOption
	if startFEN != "" {
		opt, err := chess.FEN(startFEN)
		if err != nil {
			return nil, err
		}
		opts = append(opts, opt)
	}
	g := chess.NewGame(opts...)
	codec := chess.UCI()
	for i, uci := range history {
		if _, err := g.MoveText(uci, codec, nil); err != nil {
			return nil, fmt.Errorf("replay ply %d: %w", i+1, err)
		}
	}
	return g, nil
}

func cloneGame(g *chess.Game) (*chess.Game, error) {
	if g == nil {
		return nil, fmt.Errorf("game is required")
	}
	return g.Clone(), nil
}

func gameOver(pos *chess.Position) bool {
	if pos == nil {
		return false
	}
	if pos.Outcome() != chess.NoOutcome {
		return true
	}
	return len(pos.LegalMoves()) == 0
}

func humanColorString(c chess.Color) string {
	if c == chess.Black {
		return "black"
	}
	return "white"
}

func priorMoveToSquare(g *chess.Game, planMoves []string, plyIndex int) (string, bool) {
	if plyIndex > 0 {
		uci := planMoves[plyIndex-1]
		pos, err := positionAfterPlanPrefix(g, planMoves, plyIndex-1)
		if err != nil {
			return "", false
		}
		move, err := chess.UCI().Decode(pos, uci)
		if err != nil {
			return "", false
		}
		return move.To().String(), true
	}
	return gameLastMoveToSquare(g)
}

func gameLastMoveToSquare(g *chess.Game) (string, bool) {
	moves := g.Moves()
	if len(moves) == 0 {
		return "", false
	}
	return moves[len(moves)-1].To().String(), true
}

func positionAfterPlanPrefix(g *chess.Game, planMoves []string, prefixLen int) (*chess.Position, error) {
	sim, err := cloneGame(g)
	if err != nil {
		return nil, err
	}
	codec := chess.UCI()
	for i := 0; i < prefixLen; i++ {
		if _, err := sim.MoveText(planMoves[i], codec, nil); err != nil {
			return nil, err
		}
	}
	return sim.Position(), nil
}
