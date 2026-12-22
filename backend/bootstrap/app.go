package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"

	"github.com/chof64/eve-wingman/commands"
	"github.com/chof64/eve-wingman/database/migrations"
	"github.com/chof64/eve-wingman/database/schema"
	"github.com/chof64/eve-wingman/database/seeders"
	"github.com/chof64/eve-wingman/models"
	"github.com/chof64/eve-wingman/routes"
	"github.com/chof64/eve-wingman/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
		},

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,

		Services: laravel.BuildServices(services.New),
	}
}
