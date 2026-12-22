package snapshots

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/chof64/eve-wingman/features/sde"
	"github.com/chof64/eve-wingman/services"
)

// StoreSnapshot fetches live market orders for regions into snapshots.
type StoreSnapshot struct {
	Preset  *string `json:"preset"`
	Regions []int   `json:"regions"`
}

func (f *StoreSnapshot) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Regions, rule.Each(rule.Min(1))),
	)
}

// Store refreshes every listed region's market snapshot from ESI.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSnapshot]()
	if err != nil {
		return web.Fail(err)
	}

	regions, err := sde.ResolveRegions(r, form.Preset, form.Regions)
	if err != nil {
		return web.Fail(err)
	}

	fresh, err := Refresh(r, services.From(r).ESI, regions)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"snapshots": fresh})
}
