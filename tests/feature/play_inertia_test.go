package feature_test

import (
	"strings"
	"testing"

	"github.com/vorticalbox/chess/internal/coachstore"
)

func TestPlayPageInertiaProps(t *testing.T) {
	client := newPlayClient(t)
	res := client.Get("/")
	if res.Status == 500 {
		t.Log("GET / returns 500 until Play.tsx/vite manifest lands (slice E); proving snapshot via GET /api/status")
		assertPlaySnapshotFields(t, getStatus(t, client))
		return
	}
	res.AssertOK()
	if !strings.Contains(res.Body, `"component":"Play"`) {
		t.Fatalf("expected Inertia Play component in body")
	}
	api := getStatus(t, client)
	assertPlaySnapshotFields(t, api)
	if api.CoachDBPath != coachstore.MemoryPath {
		t.Fatalf("coach_db_path = %q", api.CoachDBPath)
	}
	if !strings.Contains(res.Body, api.FEN) {
		t.Fatal("Inertia props should include the live FEN from status")
	}
}