// Package sde loads EVE Online static data (regions, solar systems, jumps,
// stations, types) from the application's database. The rows come from an
// SDE import; see Import for the expected source.
package sde

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// SDEImportNeeded reports that the static tables are empty and the SDE must
// be imported first. Handlers pass it to web.Fail, which renders a 422.
func SDEImportNeeded() error {
	return web.Errorf(http.StatusUnprocessableEntity, "EVE static data is not imported yet; run eve:sde-import first.")
}

type Region struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type SolarSystem struct {
	ID       int     `json:"id"`
	RegionID int     `json:"region_id"`
	Name     string  `json:"name"`
	Security float64 `json:"security"`
}

type Jump struct {
	FromSystemID int `json:"from_system_id"`
	ToSystemID   int `json:"to_system_id"`
}

type Station struct {
	ID       int64   `json:"id"`
	SystemID int     `json:"system_id"`
	RegionID int     `json:"region_id"`
	Name     string  `json:"name"`
	Security float64 `json:"security"`
}

type Type struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Volume float64 `json:"volume"`
}

// Data holds the static tables in memory for route finding. Route calculation
// touches these rows constantly, so callers load once and reuse the result.
type Data struct {
	Regions    []Region
	Systems    []SolarSystem
	Jumps      []Jump
	Stations   []Station
	Types      []Type
	Contraband map[int]bool
}

// Load reads every static table. It returns an error naming SDEImportNeeded
// when the tables are empty, so callers can point at the import command.
func Load(ctx context.Context) (*Data, error) {
	regions, err := db.Table("eve_regions").OrderBy("id").Get[Region](ctx)
	if err != nil {
		return nil, err
	}
	if len(regions) == 0 {
		return nil, SDEImportNeeded()
	}

	systems, err := db.Table("eve_solar_systems").OrderBy("id").Get[SolarSystem](ctx)
	if err != nil {
		return nil, err
	}

	jumps, err := db.Table("eve_solar_system_jumps").OrderBy("from_system_id").Get[Jump](ctx)
	if err != nil {
		return nil, err
	}

	stations, err := db.Table("eve_stations").OrderBy("id").Get[Station](ctx)
	if err != nil {
		return nil, err
	}

	types, err := db.Table("eve_types").OrderBy("id").Get[Type](ctx)
	if err != nil {
		return nil, err
	}

	contrabandIDs, err := db.Table("eve_contraband_types").Pluck[int](ctx, "type_id")
	if err != nil {
		return nil, err
	}

	contraband := make(map[int]bool, len(contrabandIDs))
	for _, id := range contrabandIDs {
		contraband[id] = true
	}

	return &Data{
		Regions:    regions,
		Systems:    systems,
		Jumps:      jumps,
		Stations:   stations,
		Types:      types,
		Contraband: contraband,
	}, nil
}

// Counts reports one row count per static table for status displays.
func Counts(ctx context.Context) (map[string]int, error) {
	tables := []string{
		"eve_regions",
		"eve_solar_systems",
		"eve_solar_system_jumps",
		"eve_stations",
		"eve_types",
		"eve_contraband_types",
		"eve_market_orders",
	}

	counts := make(map[string]int, len(tables))
	for _, table := range tables {
		count, err := db.Table(table).Count(ctx)
		if err != nil {
			return nil, err
		}
		counts[table] = count
	}

	return counts, nil
}
