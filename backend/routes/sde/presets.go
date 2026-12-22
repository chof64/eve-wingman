package sde

import (
	"context"

	"go.laravel.com/db"
)

const (
	RegionTheForge   = 10000002
	RegionTashMurkon = 10000020
	RegionHeimatar   = 10000030
	RegionSinqLaison = 10000032
	RegionMetropolis = 10000042
	RegionDomain     = 10000043
	RegionKhanid     = 10000049
	RegionEssence    = 10000064
)

// WormholeRegionThreshold separates k-space region IDs from wormhole space:
// every region at or above it is unreachable by gates.
const WormholeRegionThreshold = 11000000

// Preset names a canned set of market regions to fetch.
type Preset struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	Regions   []int  `json:"regions,omitempty"`
	AllKSpace bool   `json:"all_k_space,omitempty"`
}

// Presets lists the region presets in display order.
func Presets() []Preset {
	return []Preset{
		{
			Name:  "hubs-main",
			Label: "Hubs Main",
			Regions: []int{
				RegionTheForge,
				RegionDomain,
				RegionHeimatar,
				RegionSinqLaison,
			},
		},
		{
			Name:  "hubs-all",
			Label: "Hubs All",
			Regions: []int{
				RegionTheForge,
				RegionDomain,
				RegionHeimatar,
				RegionSinqLaison,
				RegionMetropolis,
				RegionEssence,
				RegionTashMurkon,
				RegionKhanid,
			},
		},
		{
			Name:      "all",
			Label:     "All (excl. wormholes)",
			AllKSpace: true,
		},
	}
}

// ResolvePreset expands a preset name to region IDs. The "all" preset reads
// every k-space region from the database; unknown names return ok == false.
func ResolvePreset(ctx context.Context, name string) (regions []int, ok bool, err error) {
	for _, preset := range Presets() {
		if preset.Name != name {
			continue
		}
		if !preset.AllKSpace {
			return preset.Regions, true, nil
		}
		ids, err := db.Table("eve_regions").
			WhereLt("id", WormholeRegionThreshold).
			OrderBy("id").
			Pluck[int](ctx, "id")
		if err != nil {
			return nil, false, err
		}
		return ids, true, nil
	}

	return nil, false, nil
}
