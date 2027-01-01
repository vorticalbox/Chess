package socratichint

import (
	"fmt"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// replayPosition applies UCI history from startFEN on a position copy.
func replayPosition(startFEN string, history []string) (*chess.Position, error) {
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	opt, err := chess.FEN(startFEN)
	if err != nil {
		return nil, fmt.Errorf("replay fen: %w", err)
	}
	pos := chess.NewGame(opt).Position()
	codec := chess.UCI()
	for i, uci := range history {
		move, err := codec.Decode(pos, uci)
		if err != nil {
			return nil, fmt.Errorf("replay ply %d uci %q: %w", i, uci, err)
		}
		pos = pos.Update(move)
	}
	return pos, nil
}

// resolveStartFEN picks an explicit start or infers it when history must end at pos.
func resolveStartFEN(explicit string, pos *chess.Position, history []string) string {
	if explicit != "" {
		return explicit
	}
	if len(history) == 0 {
		if pos != nil {
			return pos.FEN()
		}
		return coachstore.StandardStartFEN
	}
	candidates := []string{coachstore.StandardStartFEN, chess.StartingPosition().FEN()}
	if pos != nil {
		candidates = append(candidates, pos.FEN()) // anchor-only positions
	}
	target := ""
	if pos != nil {
		target = pos.FEN()
	}
	for _, start := range candidates {
		end, err := replayPosition(start, history)
		if err != nil {
			continue
		}
		if target == "" || end.FEN() == target {
			return start
		}
	}
	return coachstore.StandardStartFEN
}

func positionBeforeLast(startFEN string, pos *chess.Position, history []string) (*chess.Position, string, error) {
	if len(history) == 0 {
		return nil, "", nil
	}
	start := resolveStartFEN(startFEN, pos, history)
	last := history[len(history)-1]
	before, err := replayPosition(start, history[:len(history)-1])
	if err != nil {
		return nil, "", err
	}
	if pos != nil {
		expect, err := replayPosition(start, history)
		if err == nil && expect.FEN() != pos.FEN() {
			// History may be relative to anchor FEN only.
			before = pos
			move, err := chess.UCI().Decode(before, last)
			if err != nil {
				return nil, "", err
			}
			// Cannot unmake — skip when mismatch.
			_ = move
			return nil, "", nil
		}
	}
	return before, last, nil
}