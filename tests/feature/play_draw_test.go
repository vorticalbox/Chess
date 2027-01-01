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
	if len(st.History) >= 20 {
		t.Fatalf("history len = %d, want <20 for early threefold claim", len(st.History))
	}
	if !st.CanOfferDraw {
		t.Fatal("expected can_offer_draw true for claimable threefold before 20 plies")
	}
	if st.Status != coachstore.GameStatusActive {
		t.Fatalf("status = %q, want active until draw is claimed", st.Status)
	}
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
	if st.CanOfferDraw {
		t.Fatal("expected can_offer_draw false before 20 plies without automatic claim")
	}
	res := postDraw(t, client, st.Generation)
	if res.Accepted {
		t.Fatal("draw should be declined before 20 plies")
	}
	if res.Status.CanOfferDraw {
		t.Fatal("expected can_offer_draw false after declined mutual offer")
	}
	seedMainlineHistory(t, client, coachstore.StandardStartFEN, quietTwentyPlies(t))
	st = getStatus(t, client)
	if !st.CanOfferDraw {
		t.Fatal("expected can_offer_draw true after 20 plies")
	}
	res = postDraw(t, client, st.Generation)
	if !res.Accepted {
		t.Fatal("expected mutual draw accepted at equal eval after 20 plies")
	}
}
