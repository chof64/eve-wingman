package sde

import (
	"go.laravel.com/web"
)

// Show reports the imported static data's row counts.
func Show(r *web.Request) *web.Response {
	counts, err := Counts(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"imported": counts["eve_regions"] > 0,
		"counts":   counts,
	})
}
