package main

import (
	laravel "go.laravel.com"

	"github.com/vorticalbox/chess/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
