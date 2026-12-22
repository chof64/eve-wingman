package traderoutes

import "go.laravel.com/routing"

// Routes registers the trade-route endpoints on the eve group.
func Routes(route *routing.Router) {
	route.Post("/trade-routes", Store)
}
