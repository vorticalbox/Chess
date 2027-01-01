package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
	"github.com/vorticalbox/chess/services"
)

func TestNewGameOnUnmovedBoardClearsCoachAfterResume(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	oldID := st.Game.ID
	_ = postPlanCheck(t, client1, st.Generation, []string{"e2e4"}, "note")
	_ = postPlanChat(t, client1, st.Generation, st.FEN, "How should I open?")
	st = getStatus(t, client1)
	postWithCSRF(t, client1, "/api/new_game", map[string]any{
		"generation": st.Generation,
		"color":      "white",
		"level":      "beginner",
	}).AssertOK()
	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	if st2.Game.ID == oldID {
		t.Fatalf("expected new game_id, still %s", oldID)
	}
	if len(st2.Chat) != 0 || len(st2.Plans) != 0 {
		t.Fatalf("resumed coach data chat=%d plans=%d", len(st2.Chat), len(st2.Plans))
	}
	svc := servicesFromClient(t, client2)
	oldLoaded, err := svc.Store.LoadGame(context.Background(), oldID)
	if err != nil {
		t.Fatalf("load old game: %v", err)
	}
	if len(oldLoaded.Plans) < 1 || len(oldLoaded.Chat) < 2 {
		t.Fatalf("old game missing rows: plans=%d chat=%d", len(oldLoaded.Plans), len(oldLoaded.Chat))
	}
}

func TestPlanBranchesPersistAcrossReload(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	check := postPlanCheck(t, client1, st.Generation, []string{"e2e4"}, "note-a")
	check2 := postPlanCheck(t, client1, st.Generation, []string{"d2d4"}, "note-b")
	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	if len(st2.Plans) < 2 {
		t.Fatalf("expected >=2 plans after reload, got %d", len(st2.Plans))
	}
	ids := map[string]bool{check.PlanID: true, check2.PlanID: true}
	found := 0
	for _, p := range st2.Plans {
		if ids[p.ID] {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("reloaded plans missing ids: %+v", st2.Plans)
	}
}

func TestPlanBranchStartFENIsAnchorAfterMove(t *testing.T) {
	client := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client)
	afterMove := postMove(t, client, st.Generation, "e2e4")
	liveFEN := afterMove.Status.FEN
	check := postPlanCheck(t, client, afterMove.Status.Generation, []string{"g1f3"}, "")
	if check.StartFEN != liveFEN {
		t.Fatalf("check start_fen %q != live %q", check.StartFEN, liveFEN)
	}
	if check.StartFEN == coachstore.StandardStartFEN {
		t.Fatal("start_fen must not be branch-root after a played move")
	}
	svc := servicesFromClient(t, client)
	plans, err := svc.Store.ListPlanBranches(context.Background(), afterMove.Status.Game.ID, nil)
	if err != nil {
		t.Fatalf("list plans: %v", err)
	}
	if len(plans) != 1 || plans[0].StartFEN != liveFEN {
		t.Fatalf("stored plans: %+v live=%q", plans, liveFEN)
	}
}

func TestUndoTrimsFuturePlanBranches(t *testing.T) {
	client := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client)
	res := postMove(t, client, st.Generation, "e2e4")
	gen := res.Status.Generation
	_ = postPlanCheck(t, client, gen, []string{"g1f3"}, "at ply 2")
	st = getStatus(t, client)
	undoRes := postJSON(t, client, "/api/undo", map[string]any{"generation": st.Generation}).AssertOK()
	after := undoRes.JSON[coachsession.Status]()
	if len(after.Plans) != 0 {
		t.Fatalf("expected plans trimmed after undo, got %+v", after.Plans)
	}
}

func TestEnforceMaxFiftyPlansDropsOldest(t *testing.T) {
	client := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client)
	for i := 0; i < 51; i++ {
		_ = postPlanCheck(t, client, st.Generation, []string{"e2e4"}, "")
	}
	st = getStatus(t, client)
	if len(st.Plans) != 50 {
		t.Fatalf("plans len = %d want 50", len(st.Plans))
	}
}

func servicesFromClient(t *testing.T, client *laraveltest.Client) *services.Services {
	t.Helper()
	return services.From(client.Context())
}