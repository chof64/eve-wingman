package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/chof64/eve-wingman/features/site"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/api", site.Index)

	route.Fallback(site.Fallback)
}
