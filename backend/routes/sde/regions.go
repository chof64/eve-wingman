package sde

import (
	"context"
	"net/http"

	"go.laravel.com/web"
)

// ResolveRegions expands a preset name or an explicit region list to region
// IDs, rejecting unknown presets and regions outside the SDE.
func ResolveRegions(ctx context.Context, preset *string, regions []int) ([]int, error) {
	if preset != nil && len(regions) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pass either a preset or regions, not both.")
	}

	if preset != nil {
		resolved, ok, err := ResolvePreset(ctx, *preset)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Unknown region preset %q.", *preset)
		}
		if len(resolved) == 0 {
			return nil, SDEImportNeeded()
		}

		return resolved, nil
	}

	if len(regions) == 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pass a preset or at least one region.")
	}

	known, err := knownRegionIDs(ctx)
	if err != nil {
		return nil, err
	}
	for _, region := range regions {
		if !known[region] {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Unknown region %d.", region)
		}
	}

	return regions, nil
}

func knownRegionIDs(ctx context.Context) (map[int]bool, error) {
	data, err := Load(ctx)
	if err != nil {
		return nil, err
	}

	known := make(map[int]bool, len(data.Regions))
	for _, region := range data.Regions {
		known[region.ID] = true
	}

	return known, nil
}
