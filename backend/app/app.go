package app

import (
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"

	"github.com/chof64/eve-wingman/database/migrations"
	"github.com/chof64/eve-wingman/database/schema"
	"github.com/chof64/eve-wingman/routes"
	"github.com/chof64/eve-wingman/routes/sde"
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
			cors := middleware.HandleCORS{
				Paths: []string{"*"},
			}
			if origin := os.Getenv("FRONTEND_ORIGIN"); origin != "" {
				cors.AllowedOrigins = []string{origin}
			}
			m.Replace(cors)
		},

		Configure: configure,

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: []laravel.Command{&sde.EveSDEImport{}},

		Services: laravel.BuildServices(services.New),
	}
}

// configure points the default connection at the pooler when DB_POOLED_URL
// is set, else at DB_URL, and exposes DB_URL as the direct connection that
// migrations run on with `migrate --database direct`.
func configure(cfg *config.Config, env *config.Env) {
	direct := env.String("DB_URL", "")
	cfg.Database.URL = env.String("DB_POOLED_URL", direct)
	cfg.Database.ReadHosts = env.List("DB_REPLICAS_URL")
	cfg.Database.Connections = map[string]config.Connection{
		"direct": {URL: direct},
	}
}
