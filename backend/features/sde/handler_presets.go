package sde

import (
	"go.laravel.com/web"
)

// Index lists the market region presets with their resolved region IDs.
func Index(r *web.Request) *web.Response {
	presets := Presets()
	for i, preset := range presets {
		if !preset.AllKSpace {
			continue
		}
		resolved, _, err := ResolvePreset(r, preset.Name)
		if err != nil {
			return web.Fail(err)
		}
		presets[i].Regions = resolved
	}

	return web.JSON(map[string]any{"presets": presets})
}
