package app

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"

	"github.com/chof64/eve-wingman/database/migrations"
	"github.com/chof64/eve-wingman/database/schema"
	"github.com/chof64/eve-wingman/routes"
	"github.com/chof64/eve-wingman/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/",
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.HandleCORS{
				Paths: []string{"*"},
			})
		},

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: Commands,

		Services: laravel.BuildServices(services.New),
	}
}
