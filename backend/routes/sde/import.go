package sde

import (
	"context"
	"database/sql"
	"fmt"

	"go.laravel.com/db"

	_ "modernc.org/sqlite"
)

// Dump tables in the Fuzzwork SQLite SDE this import reads.
const (
	dumpRegions    = "mapRegions"
	dumpSystems    = "mapSolarSystems"
	dumpJumps      = "mapSolarSystemJumps"
	dumpStations   = "staStations"
	dumpTypes      = "invTypes"
	dumpContraband = "invContrabandTypes"
)

// importChunk caps rows per upsert so one statement stays under every
// database's parameter limit.
const importChunk = 200

// ProgressFunc hears each table's final row count as the import finishes it.
type ProgressFunc func(table string, rows int)

// Import reads the EVE static tables from a Fuzzwork SQLite dump file into
// the application's database, upserting over previous imports. It reports
// one row count per application table.
func Import(ctx context.Context, dumpPath string, progress ProgressFunc) (map[string]int, error) {
	dump, err := sql.Open("sqlite", dumpPath)
	if err != nil {
		return nil, fmt.Errorf("sde: opening dump %s: %w", dumpPath, err)
	}
	defer dump.Close()

	if progress == nil {
		progress = func(string, int) {}
	}
	counts := make(map[string]int)

	collect := func(query string, scan func(rows *sql.Rows) (db.Values, error)) ([]db.Values, error) {
		rows, err := dump.QueryContext(ctx, query)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		var out []db.Values
		for rows.Next() {
			values, err := scan(rows)
			if err != nil {
				return nil, err
			}
			out = append(out, values)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

		return out, nil
	}

	steps := []struct {
		table  string
		query  string
		unique []string
		scan   func(rows *sql.Rows) (db.Values, error)
	}{
		{
			table:  "eve_regions",
			query:  "select regionID, regionName from " + dumpRegions,
			unique: []string{"id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var id int
				var name string
				if err := rows.Scan(&id, &name); err != nil {
					return nil, err
				}
				return db.Values{"id": id, "name": name}, nil
			},
		},
		{
			table:  "eve_solar_systems",
			query:  "select solarSystemID, regionID, solarSystemName, security from " + dumpSystems,
			unique: []string{"id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var id, region int
				var name string
				var security float64
				if err := rows.Scan(&id, &region, &name, &security); err != nil {
					return nil, err
				}
				return db.Values{"id": id, "region_id": region, "name": name, "security": security}, nil
			},
		},
		{
			table:  "eve_solar_system_jumps",
			query:  "select fromSolarSystemID, toSolarSystemID from " + dumpJumps,
			unique: []string{"from_system_id", "to_system_id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var from, to int
				if err := rows.Scan(&from, &to); err != nil {
					return nil, err
				}
				return db.Values{"from_system_id": from, "to_system_id": to}, nil
			},
		},
		{
			table: "eve_stations",
			query: `select s.stationID, s.solarSystemID, s.regionID, s.stationName, sys.security
				from ` + dumpStations + ` s join ` + dumpSystems + ` sys on sys.solarSystemID = s.solarSystemID`,
			unique: []string{"id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var id int64
				var system, region int
				var name string
				var security float64
				if err := rows.Scan(&id, &system, &region, &name, &security); err != nil {
					return nil, err
				}
				return db.Values{"id": id, "system_id": system, "region_id": region, "name": name, "security": security}, nil
			},
		},
		{
			table:  "eve_types",
			query:  "select typeID, typeName, volume from " + dumpTypes,
			unique: []string{"id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var id int
				var name string
				var volume float64
				if err := rows.Scan(&id, &name, &volume); err != nil {
					return nil, err
				}
				return db.Values{"id": id, "name": name, "volume": volume}, nil
			},
		},
		{
			table:  "eve_contraband_types",
			query:  "select distinct typeID from " + dumpContraband,
			unique: []string{"type_id"},
			scan: func(rows *sql.Rows) (db.Values, error) {
				var id int
				if err := rows.Scan(&id); err != nil {
					return nil, err
				}
				return db.Values{"type_id": id}, nil
			},
		},
	}

	for _, step := range steps {
		values, err := collect(step.query, step.scan)
		if err != nil {
			return nil, fmt.Errorf("sde: reading %s: %w", step.table, err)
		}

		if err := store(ctx, step.table, step.unique, values); err != nil {
			return nil, fmt.Errorf("sde: storing %s: %w", step.table, err)
		}

		counts[step.table] = len(values)
		progress(step.table, len(values))
	}

	return counts, nil
}

func store(ctx context.Context, table string, unique []string, rows []db.Values) error {
	for start := 0; start < len(rows); start += importChunk {
		end := min(start+importChunk, len(rows))
		if _, err := db.Table(table).Upsert(ctx, rows[start:end], unique, nil); err != nil {
			return err
		}
	}

	return nil
}
