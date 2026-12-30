package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/vorticalbox/chess/handlers/health"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", health.Show)
	route.Get("/version", version)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
