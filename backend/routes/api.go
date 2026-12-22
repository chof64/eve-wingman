package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/chof64/eve-wingman/routes/market-snapshots"
	"github.com/chof64/eve-wingman/routes/sde"
	"github.com/chof64/eve-wingman/routes/trade-routes"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	eve := route.Prefix("/eve")
	sde.Routes(eve)
	snapshots.Routes(eve)
	traderoutes.Routes(eve)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
