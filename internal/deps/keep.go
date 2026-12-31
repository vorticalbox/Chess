// Package deps keeps Phase 0 core modules in the non-test build graph so
// go mod tidy cannot drop them. Chess rules and CoachLLM wiring live elsewhere.
package deps

import (
	_ "github.com/corentings/chess/v3"
	_ "go.laravel.com/ai"
)
