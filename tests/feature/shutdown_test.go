package feature_test

import (
	"context"
	"testing"

	"github.com/vorticalbox/chess/internal/shutdown"
	"github.com/vorticalbox/chess/tests"
)

func TestTheShutdownTickClosesRegisteredResources(t *testing.T) {
	shutdown.Reset()
	t.Cleanup(shutdown.Reset)

	closed := false
	shutdown.Register(func(context.Context) error {
		closed = true
		return nil
	})

	client := tests.New(t)
	if err := client.Tick("close-runtime-resources"); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	if !closed {
		t.Fatal("shutdown tick did not run registered closers")
	}
}
