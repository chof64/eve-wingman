package snapshots

import (
	"context"
	"fmt"
	"time"

	"github.com/chof64/eve-wingman/shared/esi"
)

// Refresh fetches every listed region from ESI and stores the orders,
// reporting each snapshot's freshness.
func Refresh(ctx context.Context, client *esi.Client, regions []int) ([]SnapshotFreshness, error) {
	for _, region := range regions {
		orders, err := client.RegionOrders(ctx, region)
		if err != nil {
			return nil, err
		}
		if err := ReplaceRegion(ctx, region, orders, time.Now().UTC()); err != nil {
			return nil, fmt.Errorf("snapshots: storing region %d: %w", region, err)
		}
	}

	return Freshness(ctx, regions)
}

// EnsureFresh refreshes only the regions with no snapshot or one older than
// the TTL, then reports every region's freshness.
func EnsureFresh(ctx context.Context, client *esi.Client, regions []int) ([]SnapshotFreshness, error) {
	fresh, err := Freshness(ctx, regions)
	if err != nil {
		return nil, err
	}

	if stale := Stale(fresh, time.Now().UTC()); len(stale) > 0 {
		if _, err := Refresh(ctx, client, stale); err != nil {
			return nil, err
		}

		return Freshness(ctx, regions)
	}

	return fresh, nil
}
