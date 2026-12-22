package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEveTables(ctx context.Context) error {
	if err := schema.Create(ctx, "eve_regions", func(table *schema.Blueprint) {
		table.Integer("id").Primary()
		table.String("name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "eve_solar_systems", func(table *schema.Blueprint) {
		table.Integer("id").Primary()
		table.Integer("region_id").Index()
		table.String("name")
		table.Double("security")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "eve_solar_system_jumps", func(table *schema.Blueprint) {
		table.Integer("from_system_id")
		table.Integer("to_system_id")
		table.Primary("from_system_id", "to_system_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "eve_stations", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.Integer("system_id").Index()
		table.Integer("region_id").Index()
		table.String("name")
		table.Double("security")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "eve_types", func(table *schema.Blueprint) {
		table.Integer("id").Primary()
		table.String("name")
		table.Double("volume")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "eve_contraband_types", func(table *schema.Blueprint) {
		table.Integer("type_id").Primary()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "eve_market_orders", func(table *schema.Blueprint) {
		table.BigInteger("order_id").Primary()
		table.Integer("region_id").Index()
		table.Integer("type_id").Index()
		table.Integer("system_id")
		table.BigInteger("station_id")
		table.Double("price")
		table.Integer("volume_remaining")
		table.Integer("volume_total")
		table.Integer("min_volume")
		table.Boolean("is_buy")
		table.Timestamp("issued_at")
		table.Integer("duration")
		table.String("range").Length(16)
		table.Timestamp("fetched_at").Index()
	})
}
