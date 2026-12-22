package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_21_000001_create_eve_tables", Run: createEveTables},
}
