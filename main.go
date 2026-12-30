package main

import (
	laravel "go.laravel.com"

	"github.com/vorticalbox/chess/bootstrap"
)

func main() {
	// laravel.Run serves until SIGINT/SIGTERM, then waits for in-flight
	// work and RunOnShutdown ticks (see bootstrap.Options).
	laravel.Run(bootstrap.Options())
}
