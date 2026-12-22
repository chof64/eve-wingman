package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/chof64/eve-wingman/features/market-snapshots"
	"github.com/chof64/eve-wingman/features/sde"
	"github.com/chof64/eve-wingman/features/trade-routes"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	eve := route.Prefix("/eve")
	eve.Get("/region-presets", sde.Index)
	eve.Get("/sde", sde.Show)
	eve.Post("/market-snapshots", snapshots.Store)
	eve.Post("/trade-routes", traderoutes.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
