package snapshots

import "go.laravel.com/routing"

// Routes registers the market-snapshot endpoints on the eve group.
func Routes(route *routing.Router) {
	route.Post("/market-snapshots", Store)
}
