// Package snapshots stores market orders fetched from ESI per region and
// tracks each snapshot's freshness, so route finding can reuse recent data
// instead of refetching every time.
package snapshots

import (
	"context"
	"time"

	"go.laravel.com/db"

	"github.com/chof64/eve-wingman/shared/esi"
)

// SnapshotTTL is how long a stored region snapshot stays fresh before route
// finding refetches it from ESI.
const SnapshotTTL = 10 * time.Minute

// snapshotChunk caps rows per insert so one statement stays under every
// database's parameter limit.
const snapshotChunk = 50

// SnapshotFreshness describes one region's stored orders.
type SnapshotFreshness struct {
	RegionID  int        `json:"region_id"`
	Orders    int        `json:"orders"`
	FetchedAt *time.Time `json:"fetched_at"`
}

// ReplaceRegion swaps one region's stored orders for a fresh fetch.
func ReplaceRegion(ctx context.Context, regionID int, orders []esi.Order, fetchedAt time.Time) error {
	if _, err := db.Table("eve_market_orders").WhereEq("region_id", regionID).Delete(ctx); err != nil {
		return err
	}

	for start := 0; start < len(orders); start += snapshotChunk {
		end := min(start+snapshotChunk, len(orders))
		rows := make([]db.Values, 0, end-start)
		for _, order := range orders[start:end] {
			rows = append(rows, db.Values{
				"order_id":         order.OrderID,
				"region_id":        regionID,
				"type_id":          order.TypeID,
				"system_id":        order.SystemID,
				"station_id":       order.LocationID,
				"price":            order.Price,
				"volume_remaining": order.VolumeRemaining,
				"volume_total":     order.VolumeTotal,
				"min_volume":       order.MinVolume,
				"is_buy":           order.IsBuy,
				"issued_at":        order.Issued,
				"duration":         order.Duration,
				"range":            string(order.Range),
				"fetched_at":       fetchedAt,
			})
		}
		if err := db.Table("eve_market_orders").Insert(ctx, rows...); err != nil {
			return err
		}
	}

	return nil
}

// LoadRegions reads stored orders for regions. The orders carry no names;
// FindRoutes enriches them from the SDE.
func LoadRegions(ctx context.Context, regionIDs []int) ([]Order, error) {
	if len(regionIDs) == 0 {
		return nil, nil
	}

	return db.Table("eve_market_orders").WhereIn("region_id", regionIDs).Get[Order](ctx)
}

// Freshness reports each region's stored order count and newest fetch.
func Freshness(ctx context.Context, regionIDs []int) ([]SnapshotFreshness, error) {
	fresh := make([]SnapshotFreshness, 0, len(regionIDs))
	for _, regionID := range regionIDs {
		count, err := db.Table("eve_market_orders").WhereEq("region_id", regionID).Count(ctx)
		if err != nil {
			return nil, err
		}

		entry := SnapshotFreshness{RegionID: regionID, Orders: count}
		if count > 0 {
			newest, err := db.Table("eve_market_orders").
				WhereEq("region_id", regionID).
				OrderByDesc("fetched_at").
				Limit(1).
				Value[time.Time](ctx, "fetched_at")
			if err != nil {
				return nil, err
			}
			entry.FetchedAt = &newest
		}
		fresh = append(fresh, entry)
	}

	return fresh, nil
}

// Stale returns the regions with no snapshot or one older than the TTL.
func Stale(fresh []SnapshotFreshness, now time.Time) []int {
	var stale []int
	for _, entry := range fresh {
		if entry.FetchedAt == nil || now.Sub(*entry.FetchedAt) > SnapshotTTL {
			stale = append(stale, entry.RegionID)
		}
	}

	return stale
}
