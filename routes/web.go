package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/vorticalbox/chess/handlers/play"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", play.Show)

	api := route.Prefix("/api")
	api.Get("/status", play.Status)
	api.Get("/games", play.ListGames)
	api.Get("/profile", play.Profile)
	api.Get("/pgn", play.PGN)

	api.Post("/new_game", play.NewGame)
	api.Post("/model", play.SetModel)
	api.Post("/level", play.SetLevel)
	api.Post("/move", play.Move)
	api.Post("/move/coach", play.MoveCoach)
	api.Post("/undo", play.Undo)
	api.Post("/resign", play.Resign)
	api.Post("/draw", play.Draw)
	api.Post("/games/load", play.LoadGame)
	api.Post("/plan/legal", play.PlanLegal)
	api.Post("/plan/check", play.CheckPlan)
	api.Post("/plan/coach", play.PlanCoach)
	api.Post("/plan/chat", play.PlanChat)
	api.Post("/hint", play.Hint)
	api.Post("/branch/fork", play.BranchFork)
	api.Post("/branch/switch", play.BranchSwitch)
	api.Post("/branch/delete", play.BranchDelete)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
