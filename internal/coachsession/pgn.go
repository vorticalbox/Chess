package coachsession

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/corentings/chess/v3"

	"github.com/vorticalbox/chess/internal/coachstore"
)

// ExportPGN returns PGN text for the active mainline.
func (s *ChessCoachSession) ExportPGN() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.exportPGNUnlocked(), nil
}

func (s *ChessCoachSession) exportPGNUnlocked() string {
	branch := activeBranch(s.loaded)
	startFEN := branch.StartFEN
	if startFEN == "" {
		startFEN = coachstore.StandardStartFEN
	}
	game, err := buildChessGame(startFEN, s.history)
	if err != nil {
		return ""
	}
	white, black := pgnPlayerNames(s.humanColor)
	result := "*"
	if s.loaded.Game.Result != nil && *s.loaded.Game.Result != "" {
		result = *s.loaded.Game.Result
	}
	game.SetTag("Event", "Chess Coach")
	game.SetTag("Site", "Local")
	game.SetTag("White", white)
	game.SetTag("Black", black)
	game.SetTag("Result", result)
	var buf bytes.Buffer
	_ = game.WritePGN(&buf)
	return strings.TrimSpace(buf.String()) + "\n"
}

func pgnPlayerNames(human chess.Color) (white, black string) {
	if human == chess.White {
		return "Player", "Stockfish"
	}
	return "Stockfish", "Player"
}

// PGNString is a convenience alias used in tests.
func (s *ChessCoachSession) PGNString() string {
	out, _ := s.ExportPGN()
	return out
}

func parsePGNHeaders(pgn string) (map[string]string, error) {
	r := strings.NewReader(pgn)
	parsed, err := chess.ParsePGN(r)
	if err != nil {
		return nil, fmt.Errorf("parse pgn: %w", err)
	}
	return parsed.Tags(), nil
}