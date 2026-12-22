package traderoutes

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/chof64/eve-wingman/features/market-snapshots"
	"github.com/chof64/eve-wingman/features/sde"
	"github.com/chof64/eve-wingman/services"
)

// SettingsInput overlays the default route-finding settings; every field
// left out keeps its default.
type SettingsInput struct {
	MinBaseProfit         *float64 `json:"min_base_profit"`
	MinFillerProfit       *float64 `json:"min_filler_profit"`
	MinProfitPerJump      *float64 `json:"min_profit_per_jump"`
	Capital               *float64 `json:"capital"`
	MaxCargo              *float64 `json:"max_cargo"`
	AccountingSkill       *int     `json:"accounting_skill"`
	LocationSystemID      *int     `json:"location_system_id"`
	HighSecOnly           *bool    `json:"high_sec_only"`
	IgnoreNullSecStations *bool    `json:"ignore_null_sec_stations"`
	IgnoreContraband      *bool    `json:"ignore_contraband"`
	Limit                 *int     `json:"limit"`
}

func (s *SettingsInput) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.MinBaseProfit, rule.Min(0.0)),
		rule.Field(&s.MinFillerProfit, rule.Min(0.0)),
		rule.Field(&s.MinProfitPerJump, rule.Min(0.0)),
		rule.Field(&s.Capital, rule.Min(0.0)),
		rule.Field(&s.MaxCargo, rule.Min(0.0)),
		rule.Field(&s.AccountingSkill, rule.Between(0, 5)),
		rule.Field(&s.LocationSystemID, rule.Min(1)),
		rule.Field(&s.Limit, rule.Between(1, 100)),
	)
}

// StoreTradeRoutes finds profitable hauls across regions.
type StoreTradeRoutes struct {
	Preset   *string        `json:"preset"`
	Regions  []int          `json:"regions"`
	Settings *SettingsInput `json:"settings"`
}

func (f *StoreTradeRoutes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Regions, rule.Each(rule.Min(1))),
	)
}

// Store refreshes stale market snapshots, then ranks the profitable trips.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTradeRoutes]()
	if err != nil {
		return web.Fail(err)
	}

	regions, err := sde.ResolveRegions(r, form.Preset, form.Regions)
	if err != nil {
		return web.Fail(err)
	}

	data, err := sde.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	fresh, err := snapshots.EnsureFresh(r, services.From(r).ESI, regions)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := snapshots.LoadRegions(r, regions)
	if err != nil {
		return web.Fail(err)
	}

	settings := DefaultSettings()
	if form.Settings != nil {
		form.Settings.overlay(&settings)
	}

	trips := FindRoutes(orders, data, settings)
	if trips == nil {
		trips = []Trip{}
	}

	return web.JSON(map[string]any{
		"trips":     trips,
		"regions":   regions,
		"snapshots": fresh,
		"settings":  settings,
	})
}

func (s *SettingsInput) overlay(settings *Settings) {
	if s.MinBaseProfit != nil {
		settings.MinBaseProfit = *s.MinBaseProfit
	}
	if s.MinFillerProfit != nil {
		settings.MinFillerProfit = *s.MinFillerProfit
	}
	if s.MinProfitPerJump != nil {
		settings.MinProfitPerJump = *s.MinProfitPerJump
	}
	if s.Capital != nil {
		settings.Capital = *s.Capital
	}
	if s.MaxCargo != nil {
		settings.MaxCargo = *s.MaxCargo
	}
	if s.AccountingSkill != nil {
		settings.AccountingSkill = *s.AccountingSkill
	}
	if s.LocationSystemID != nil {
		settings.LocationSystemID = *s.LocationSystemID
	}
	if s.HighSecOnly != nil {
		settings.HighSecOnly = *s.HighSecOnly
	}
	if s.IgnoreNullSecStations != nil {
		settings.IgnoreNullSecStations = *s.IgnoreNullSecStations
	}
	if s.IgnoreContraband != nil {
		settings.IgnoreContraband = *s.IgnoreContraband
	}
	if s.Limit != nil {
		settings.Limit = *s.Limit
	}
}
