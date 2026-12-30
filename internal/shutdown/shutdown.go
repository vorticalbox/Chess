// Package shutdown holds an ordered closer list that Phase 1 can extend
// with AnalysisEngine.Close, OpponentEngine.Close, and later SQLite stores.
// Laravel already stops the HTTP server on SIGINT/SIGTERM; this registry
// runs from a documented RunOnShutdown tick after in-flight work finishes.
package shutdown

import (
	"context"
	"errors"
	"sync"
)

// Closer releases a process-owned resource during graceful shutdown.
type Closer func(ctx context.Context) error

var (
	mu      sync.Mutex
	closers []Closer
)

// Register appends a closer. Closers run in reverse registration order.
func Register(closer Closer) {
	if closer == nil {
		return
	}

	mu.Lock()
	defer mu.Unlock()
	closers = append(closers, closer)
}

// CloseAll runs every registered closer. It is safe to call more than once;
// a successful pass clears the list so a later call is a no-op.
func CloseAll(ctx context.Context) error {
	mu.Lock()
	pending := closers
	closers = nil
	mu.Unlock()

	var errs []error
	for i := len(pending) - 1; i >= 0; i-- {
		if err := pending[i](ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// Reset clears the registry. Tests use it so packages do not leak closers.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	closers = nil
}
