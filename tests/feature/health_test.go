package feature_test

import (
	"testing"

	"github.com/vorticalbox/chess/tests"
)

func TestTheHealthEndpointReportsOK(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/health").
		AssertOK().
		AssertHeader("Content-Type", "application/json").
		AssertExactJSON(map[string]string{"status": "ok"})
}
