package site

import (
	"net/http"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Index describes the JSON API. The static SPA in backend/public/ (when built) takes
// precedence for browsers, since the router serves static files first.
func Index(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"app":     config.From(r).App.Name,
		"laravel": laravel.Version,
		"docs":    "https://github.com/chof64/eve-wingman#readme",
		"api": map[string]string{
			"version":        "/api/version",
			"regionPresets":  "/api/eve/region-presets",
			"findRoutes":     "POST /api/eve/trade-routes",
			"sdeStatus":      "/api/eve/sde",
			"marketSnapshot": "POST /api/eve/market-snapshots",
		},
	})
}

// Fallback answers requests no route or static file matched. API paths and
// JSON clients get a JSON 404, while browsers fall back to the SPA's
// index.html when the frontend has been built, so client-side routes resolve.
func Fallback(r *web.Request) *web.Response {
	if r.Is("api/*") || r.ExpectsJSON() {
		return web.Abort(http.StatusNotFound)
	}

	index := config.From(r).App.PublicPath("index.html")
	if _, err := os.Stat(index); err == nil {
		return web.File(index)
	}

	return Index(r)
}
