package feature_test

import (
	"testing"

	"github.com/vorticalbox/chess/internal/coachstore"
)

func TestDrawClaimThreefold(t *testing.T) {
	client := newPlayClient(t)
	seed := []string{"g1f3", "g8f6", "f3g1", "f6g8", "g1f3", "g8f6", "f3g1", "f6g8"}
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, seed)
	st := getStatus(t, client)
	res := postDraw(t, client, st.Generation)
	if !res.Accepted {
		t.Fatal("expected threefold draw accepted")
	}
	if res.Status.Result == nil || *res.Status.Result != "1/2-1/2" {
		t.Fatalf("result = %v, want 1/2-1/2", res.Status.Result)
	}
}

func TestDrawAgreementEvalGate(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postDraw(t, client, st.Generation)
	if res.Accepted {
		t.Fatal("draw should be declined before 20 plies")
	}
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, quietTwentyPlies(t))
	st = getStatus(t, client)
	res = postDraw(t, client, st.Generation)
	if !res.Accepted {
		t.Fatal("expected mutual draw accepted at equal eval after 20 plies")
	}
}