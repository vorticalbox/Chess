package shutdown

import (
	"context"
	"errors"
	"testing"
)

func TestCloseAllRunsClosersInReverseOrder(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	var order []string
	Register(func(context.Context) error {
		order = append(order, "first")
		return nil
	})
	Register(func(context.Context) error {
		order = append(order, "second")
		return nil
	})

	if err := CloseAll(context.Background()); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}
	if len(order) != 2 || order[0] != "second" || order[1] != "first" {
		t.Fatalf("close order = %v, want [second first]", order)
	}

	if err := CloseAll(context.Background()); err != nil {
		t.Fatalf("second CloseAll: %v", err)
	}
	if len(order) != 2 {
		t.Fatalf("second CloseAll ran closers again: %v", order)
	}
}

func TestCloseAllJoinsCloserErrors(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	Register(func(context.Context) error { return errors.New("engine") })
	Register(func(context.Context) error { return errors.New("store") })

	err := CloseAll(context.Background())
	if err == nil {
		t.Fatal("CloseAll returned nil, want joined closer errors")
	}
	if got := err.Error(); got != "store\nengine" && got != "engine\nstore" {
		t.Fatalf("CloseAll error = %q, want both closer errors", got)
	}
}

func TestRegisterIgnoresNil(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	Register(nil)
	if err := CloseAll(context.Background()); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}
}
