package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/vorticalbox/chess/commands"
	"github.com/vorticalbox/chess/database/migrations"
	"github.com/vorticalbox/chess/database/schema"
	"github.com/vorticalbox/chess/database/seeders"
	"github.com/vorticalbox/chess/internal/shutdown"
	"github.com/vorticalbox/chess/jobs"
	"github.com/vorticalbox/chess/listeners"
	"github.com/vorticalbox/chess/models"
	"github.com/vorticalbox/chess/resources"
	"github.com/vorticalbox/chess/routes"
	"github.com/vorticalbox/chess/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		// laravel.Run already stops the HTTP server on SIGINT/SIGTERM.
		// This tick is the documented shutdown hook: it runs once after
		// in-flight work finishes so Phase 1 can close engines and stores.
		// Every is long because Tick.Run also fires on the interval; closing
		// live resources on a timer would tear down a still-serving process.
		Ticks: []laravel.Tick{
			{
				Name:          "close-runtime-resources",
				Every:         365 * 24 * time.Hour,
				When:          func(host laravel.Host) bool { return host.IsServer() },
				Run:           shutdown.CloseAll,
				RunOnShutdown: true,
			},
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
