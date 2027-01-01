package feature_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/coachstore"
)

func TestPlayPageInertiaProps(t *testing.T) {
	client := newPlayClient(t)
	res := client.Get("/").AssertOK().AssertInertia("Play")
	st := inertiaPlayStatus(t, res)
	assertPlaySnapshotFields(t, st)
	if st.CoachDBPath != coachstore.MemoryPath {
		t.Fatalf("coach_db_path = %q, want %q", st.CoachDBPath, coachstore.MemoryPath)
	}
}
