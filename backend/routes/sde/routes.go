package sde

import "go.laravel.com/routing"

// Routes registers the static-data endpoints on the eve group.
func Routes(route *routing.Router) {
	route.Get("/region-presets", Index)
	route.Get("/sde", Show)
}
