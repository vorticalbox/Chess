package feature_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/services"
)

func TestStockfishPlaySmoke(t *testing.T) {
	path, err := engine.FindStockfish("")
	if err != nil {
		t.Skip("stockfish not available locally")
	}
	client := newPlayClient(t)
	svc := services.From(client.Context())
	analysis, err := engine.NewStockfishAnalysisEngine(path)
	if err != nil {
		t.Skipf("stockfish analysis: %v", err)
	}
	t.Cleanup(func() { _ = analysis.Close() })
	opponent := engine.NewStockfishOpponentEngine(path)
	t.Cleanup(func() { _ = opponent.Close() })
	svc.Analysis = analysis
	svc.Opponent = opponent
	rehydrateSession(t, client)
	st := getStatus(t, client)
	postMove(t, client, st.Generation, "e2e4")
}