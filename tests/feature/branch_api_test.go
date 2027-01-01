package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/corentings/chess/v3"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/coachstore"
)

func postBranchFork(t *testing.T, client *laraveltest.Client, body map[string]any) *webtest.Response {
	t.Helper()
	return postJSON(t, client, "/api/branch/fork", body)
}

func TestForkRequiresParentBranchIDHTTP(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postBranchFork(t, client, map[string]any{
		"generation": st.Generation,
		"ply_index":  0,
		"label":      "x",
	})
	if res.Status != http.StatusBadRequest && res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d body=%s", res.Status, res.Body)
	}
	if !strings.Contains(res.Body, "parent_branch_id") {
		t.Fatalf("body=%s", res.Body)
	}
}

func TestBranchRoutesCSRF(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	routes := []string{"/api/branch/fork", "/api/branch/switch", "/api/branch/delete"}
	for _, path := range routes {
		body := map[string]any{"generation": st.Generation}
		if path == "/api/branch/fork" {
			body["parent_branch_id"] = coachstore.MainBranchID
			body["ply_index"] = 0
		}
		if path == "/api/branch/switch" || path == "/api/branch/delete" {
			body["branch_id"] = coachstore.MainBranchID
		}
		assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON(path, body))
	}
	postWithCSRF(t, client, "/api/branch/fork", map[string]any{
		"generation":       st.Generation,
		"parent_branch_id": coachstore.MainBranchID,
		"ply_index":        0,
		"label":            "csrf ok",
	}).AssertOK()
}

func TestBranchForkSameOriginOK(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postBranchFork(t, client, map[string]any{
		"generation":        st.Generation,
		"parent_branch_id":  coachstore.MainBranchID,
		"ply_index":         0,
		"label":             "api fork",
		"seed_moves":        []string{"e2e4"},
	}).AssertOK()
	out := res.JSON[coachsession.Status]()
	if out.Game.ActiveBranchID == coachstore.MainBranchID {
		t.Fatalf("expected active fork, got main")
	}
}

func TestTwentyFirstForkRejectedHTTP(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	gen := st.Generation
	for i := 0; i < 20; i++ {
		res := postBranchFork(t, client, map[string]any{
			"generation":       gen,
			"parent_branch_id": coachstore.MainBranchID,
			"ply_index":        0,
		}).AssertOK()
		gen = res.JSON[coachsession.Status]().Generation
		_ = postJSON(t, client, "/api/branch/switch", map[string]any{
			"generation": gen,
			"branch_id":  coachstore.MainBranchID,
		}).AssertOK()
		gen++
	}
	res := postBranchFork(t, client, map[string]any{
		"generation":       gen,
		"parent_branch_id": coachstore.MainBranchID,
		"ply_index":        0,
	}).AssertStatus(http.StatusBadRequest)
	if !strings.Contains(res.Body, "at most 20 forks per game") {
		t.Fatalf("body=%q", res.Body)
	}
}

func TestForkFromOpponentTurnPlayableHTTP(t *testing.T) {
	client := newPlayClient(t)
	swapScriptedOpponent(t, client, "d7d5", "d7d5", "g8f6")
	st := getStatus(t, client)
	st = postMove(t, client, st.Generation, "e2e4").Status
	res := postBranchFork(t, client, map[string]any{
		"generation":       st.Generation,
		"parent_branch_id": coachstore.MainBranchID,
		"ply_index":        1,
		"label":            "after e4",
	}).AssertOK()
	out := res.JSON[coachsession.Status]()
	if out.FEN == "" || !out.CanHint || !out.CanPlan {
		t.Fatalf("fork not playable: fen=%q hint=%v plan=%v", out.FEN, out.CanHint, out.CanPlan)
	}
	pos, err := chess.ParseFEN(out.FEN)
	if err != nil {
		t.Fatal(err)
	}
	if pos.Turn() != chess.White {
		t.Fatalf("want white to move after fork auto-reply, fen=%s", out.FEN)
	}
	after := postMove(t, client, out.Generation, "g1f3").Status
	if len(after.History) < 4 {
		t.Fatalf("history len=%d after human move in fork", len(after.History))
	}
}

func TestSandboxResignHTTP409(t *testing.T) {
	client := newPlayClient(t)
	swapScriptedOpponent(t, client, "e7e5", "b8c6", "a7a6", "g8f6")
	st := getStatus(t, client)
	for _, uci := range []string{"e2e4", "g1f3", "f1b5", "b5a4"} {
		st = postMove(t, client, st.Generation, uci).Status
	}
	res := postBranchFork(t, client, map[string]any{
		"generation":       st.Generation,
		"parent_branch_id": coachstore.MainBranchID,
		"ply_index":        8,
	}).AssertOK()
	st = res.JSON[coachsession.Status]()
	res2 := postJSON(t, client, "/api/resign", map[string]any{"generation": st.Generation}).AssertOK()
	st2 := res2.JSON[coachsession.Status]()
	postJSON(t, client, "/api/move", map[string]any{
		"generation": st2.Generation,
		"uci":        "b2b3",
	}).AssertStatus(http.StatusConflict)
}

func TestCannotDeleteMainBranchHTTP(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/branch/delete", map[string]any{
		"generation": st.Generation,
		"branch_id":  coachstore.MainBranchID,
	}).AssertStatus(http.StatusBadRequest)
}

func TestBranchStaleGenerationHTTP(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postBranchFork(t, client, map[string]any{
		"generation":       st.Generation - 1,
		"parent_branch_id": coachstore.MainBranchID,
		"ply_index":        0,
	}).AssertStatus(http.StatusBadRequest)
}