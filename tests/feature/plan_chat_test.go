package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/vorticalbox/chess/internal/coachsession"
	"github.com/vorticalbox/chess/internal/planchat"
)

func postPlanChat(t *testing.T, client *laraveltest.Client, gen int64, fen, message string) coachsession.PlanChatResponse {
	t.Helper()
	res := postJSON(t, client, "/api/plan/chat", map[string]any{
		"generation": gen,
		"fen":        fen,
		"message":    message,
		"model":      "",
	}).AssertOK()
	return res.JSON[coachsession.PlanChatResponse]()
}

func TestPlanChatRequiresCSRF(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	body := map[string]any{
		"generation": st.Generation,
		"fen":        st.FEN,
		"message":    "Why is the center important?",
	}
	assertForbiddenCSRF(t, client.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON("/api/plan/chat", body))
	postWithCSRF(t, client, "/api/plan/chat", body).AssertOK()
}

func TestPlanChatStaleGeneration(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/plan/chat", map[string]any{
		"generation": st.Generation - 1,
		"fen":        st.FEN,
		"message":    "hello",
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanChatFenMismatch(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	postJSON(t, client, "/api/plan/chat", map[string]any{
		"generation": st.Generation,
		"fen":        "invalid",
		"message":    "hello",
	}).AssertStatus(http.StatusBadRequest)
}

func TestPlanChatRevealInsteadNotAmbiguous(t *testing.T) {
	client := newPlayClient(t)
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "g8f6", "d2d4", "e5d4", "e4e5"}
	seedMainlineHistory(t, client, "", moves)
	st := getStatus(t, client)
	ambiguous := planchat.RenderAmbiguousTemplate()
	res := postJSON(t, client, "/api/plan/chat", map[string]any{
		"generation":    st.Generation,
		"fen":           st.FEN,
		"message":       "What should I play instead?",
		"model":         "",
		"reveal_answer": true,
	}).AssertOK().JSON[coachsession.PlanChatResponse]()
	if res.Content == ambiguous || strings.Contains(res.Content, "play that idea on the board in Plan mode") {
		t.Fatalf("reveal treated as ambiguous: %+v", res)
	}
	if !res.AllowAnswer {
		t.Fatalf("expected allow_answer after reveal: %+v", res)
	}
}

func TestPlanChatConceptualC6Narrative(t *testing.T) {
	client := newPlayClient(t)
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "g8f6", "d2d4", "e5d4", "e4e5"}
	seedMainlineHistory(t, client, "", moves)
	st := getStatus(t, client)
	msg := "I played c6 to kick the queen and keep my pawns solid"
	res := postPlanChat(t, client, st.Generation, st.FEN, msg)
	if res.Fallback && strings.Contains(res.Content, "Plan mode") {
		t.Fatalf("conceptual narrative treated as ambiguous: %+v", res)
	}
}

func TestPlanChatLineDoesNotGrowSavedPlans(t *testing.T) {
	client := newPlayClient(t)
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "g8f6", "d2d4", "e5d4", "e4e5"}
	seedMainlineHistory(t, client, "", moves)
	st := getStatus(t, client)
	beforePlans := len(st.Plans)
	fen := st.FEN
	_ = postPlanChat(t, client, st.Generation, fen, "What about Qxe5 instead?")
	after := getStatus(t, client)
	if len(after.Plans) != beforePlans {
		t.Fatalf("plans %d -> %d after line chat", beforePlans, len(after.Plans))
	}
	if after.FEN != fen {
		t.Fatalf("fen changed")
	}
}

func TestPlanChatResumeRestoresMessages(t *testing.T) {
	client1 := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client1)
	res := postPlanChat(t, client1, st.Generation, st.FEN, "How do I improve here?")
	client2 := bootSecondClient(t, client1)
	st2 := getStatus(t, client2)
	foundUser, foundCoach := false, false
	for _, msg := range st2.Chat {
		if msg.Role == "user" && strings.Contains(msg.Content, "improve") {
			foundUser = true
		}
		if msg.Role == "coach" && strings.Contains(msg.Content, res.Content) {
			foundCoach = true
		}
	}
	if !foundUser || !foundCoach {
		t.Fatalf("resume chat missing rows: user=%v coach=%v chat=%+v", foundUser, foundCoach, st2.Chat)
	}
}

func TestPlanChatOfflineNg4FallbackVisuals(t *testing.T) {
	client := newPlayClient(t)
	gen, fen, planID := ng4PlusPlanSetup(t, client)
	_ = planID
	res := postPlanChat(t, client, gen, fen, "Why does my plan fail after Ng4+?")
	if !res.Fallback || res.FallbackReason == "" {
		t.Fatalf("expected offline fallback: %+v", res)
	}
	assertNg4ThreatUIActions(t, res.UIActions)
}

func TestPlanChatResponseIncludesUIActions(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	res := postPlanChat(t, client, st.Generation, st.FEN, "What should I watch for?")
	if res.UIActions == nil {
		t.Fatal("ui_actions should be present (possibly empty slice) in JSON response")
	}
}

func TestPlanChatDividerAfterMove(t *testing.T) {
	client := newPlayClient(t, sharedCoachDBEnv(t))
	st := getStatus(t, client)
	_ = postPlanChat(t, client, st.Generation, st.FEN, "What should I watch for?")
	res := postMove(t, client, st.Generation, "e2e4")
	dividers := 0
	for _, msg := range res.Status.Chat {
		if msg.Role == "divider" {
			dividers++
		}
	}
	if dividers < 1 {
		t.Fatal("expected divider in chat after move")
	}
}