package feature_test

import (
	"testing"
)

func TestPlayPostRequiresCSRFWithoutSecFetchSite(t *testing.T) {
	client := newPlayClient(t)
	st := getStatus(t, client)
	body := map[string]any{
		"generation": st.Generation,
		"color":      "white",
		"level":      "beginner",
	}
	client.WithHeader("Sec-Fetch-Site", "cross-site").
		PostJSON("/api/new_game", body).
		AssertForbidden()

	postWithCSRF(t, client, "/api/new_game", body).AssertOK()
}