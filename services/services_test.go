package services_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/bootstrap"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/internal/engine"
	"github.com/vorticalbox/chess/services"
)

func TestNewTestingDoesNotRequireStockfish(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":        "testing",
		"APP_DEBUG":      "true",
		"CHESS_COACH_DB": ":memory:",
		"DATABASE_URL":   "sqlite::memory:",
		"STOCKFISH":      "/nonexistent/stockfish-binary",
	}))
	svc := services.From(client.Context())
	if svc.Session == nil {
		t.Fatal("expected play session")
	}
	if _, ok := svc.Analysis.(*engine.FakeAnalysisEngine); !ok {
		t.Fatalf("Analysis type %T, want *engine.FakeAnalysisEngine", svc.Analysis)
	}
	if _, ok := svc.Opponent.(*engine.FakeOpponentEngine); !ok {
		t.Fatalf("Opponent type %T, want *engine.FakeOpponentEngine", svc.Opponent)
	}
	st, err := svc.Session.Status(client.Context())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.CoachDBPath != coachstore.MemoryPath {
		t.Fatalf("coach_db_path = %q, want %q", st.CoachDBPath, coachstore.MemoryPath)
	}
	if st.StockfishFound {
		t.Fatal("stockfish_found should be false when STOCKFISH points at a missing binary")
	}
}

func TestNewTestingIgnoresDefaultCoachDBFromEnvFile(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":      "testing",
		"APP_DEBUG":    "true",
		"DATABASE_URL": "sqlite::memory:",
		"STOCKFISH":    "/nonexistent/stockfish-binary",
	}))
	st, err := services.From(client.Context()).Session.Status(client.Context())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.CoachDBPath != coachstore.MemoryPath {
		t.Fatalf("coach_db_path = %q, want %q", st.CoachDBPath, coachstore.MemoryPath)
	}
}
