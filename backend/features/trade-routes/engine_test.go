package traderoutes_test

import (
	"testing"

	"github.com/chof64/eve-wingman/features/market-snapshots"
	"github.com/chof64/eve-wingman/features/sde"
	"github.com/chof64/eve-wingman/features/trade-routes"
)

const (
	systemJita      = 30000142
	systemPerimeter = 30000144
	systemAmarr     = 30002187
	systemLowSec    = 30000001

	stationJita  = 60003760
	stationAmarr = 60008494

	typeWidget = 99999
)

func testUniverse() *sde.Data {
	return &sde.Data{
		Regions: []sde.Region{
			{ID: 10000002, Name: "The Forge"},
			{ID: 10000043, Name: "Domain"},
		},
		Systems: []sde.SolarSystem{
			{ID: systemJita, RegionID: 10000002, Name: "Jita", Security: 0.9},
			{ID: systemPerimeter, RegionID: 10000002, Name: "Perimeter", Security: 0.9},
			{ID: systemAmarr, RegionID: 10000043, Name: "Amarr", Security: 1.0},
			{ID: systemLowSec, RegionID: 10000043, Name: "Lowsec", Security: 0.3},
		},
		Jumps: []sde.Jump{
			{FromSystemID: systemJita, ToSystemID: systemPerimeter},
			{FromSystemID: systemPerimeter, ToSystemID: systemJita},
			{FromSystemID: systemPerimeter, ToSystemID: systemAmarr},
			{FromSystemID: systemAmarr, ToSystemID: systemPerimeter},
			{FromSystemID: systemAmarr, ToSystemID: systemLowSec},
			{FromSystemID: systemLowSec, ToSystemID: systemAmarr},
		},
		Stations: []sde.Station{
			{ID: stationJita, SystemID: systemJita, RegionID: 10000002, Name: "Jita IV-4", Security: 0.9},
			{ID: stationAmarr, SystemID: systemAmarr, RegionID: 10000043, Name: "Amarr VIII", Security: 1.0},
		},
		Types: []sde.Type{
			{ID: typeWidget, Name: "Widget", Volume: 10},
		},
		Contraband: map[int]bool{},
	}
}

func sellOrder(price float64, remaining int) snapshots.Order {
	return snapshots.Order{
		OrderID: 1, RegionID: 10000002, TypeID: typeWidget,
		SystemID: systemJita, StationID: stationJita,
		Price: price, VolumeRemaining: remaining, VolumeTotal: remaining,
	}
}

func buyOrder(price float64, remaining int) snapshots.Order {
	order := sellOrder(price, remaining)
	order.OrderID = 2
	order.RegionID = 10000043
	order.SystemID = systemAmarr
	order.StationID = stationAmarr
	order.IsBuy = true

	return order
}

func lenientSettings() traderoutes.Settings {
	settings := traderoutes.DefaultSettings()
	settings.MinBaseProfit = 1
	settings.MinProfitPerJump = 1
	settings.MinFillerProfit = 1
	settings.LocationSystemID = systemJita
	settings.HighSecOnly = false
	settings.IgnoreNullSecStations = false
	settings.IgnoreContraband = false

	return settings
}

func TestFindRoutesFindsASingleHopTrade(t *testing.T) {
	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(200, 100)}

	trips := traderoutes.FindRoutes(orders, testUniverse(), lenientSettings())

	if len(trips) != 1 {
		t.Fatalf("trips = %d, want 1", len(trips))
	}
	trip := trips[0]
	if trip.FromStationID != stationJita || trip.ToStationID != stationAmarr {
		t.Errorf("route = %d -> %d, want %d -> %d", trip.FromStationID, trip.ToStationID, stationJita, stationAmarr)
	}
	// 100 units: cost 10,000, proceeds 20,000, 1% tax at Accounting 5.
	if trip.Profit != 9800 {
		t.Errorf("profit = %v, want 9800", trip.Profit)
	}
	if trip.Cost != 10000 {
		t.Errorf("cost = %v, want 10000", trip.Cost)
	}
	if trip.Weight != 1000 {
		t.Errorf("weight = %v, want 1000", trip.Weight)
	}
	// Already at Jita, two jumps Jita -> Perimeter -> Amarr.
	if trip.Jumps != 2 {
		t.Errorf("jumps = %d, want 2", trip.Jumps)
	}
	if trip.ProfitPerJump != 4900 {
		t.Errorf("profit per jump = %v, want 4900", trip.ProfitPerJump)
	}
	if len(trip.Transactions) != 1 || trip.Transactions[0].Quantity != 100 {
		t.Errorf("transactions = %+v, want one of quantity 100", trip.Transactions)
	}
	if got := trip.Transactions[0].Icon(); got != "https://images.evetech.net/types/99999/icon?size=64" {
		t.Errorf("icon = %q", got)
	}
}

func TestFindRoutesCountsTravelToTheStart(t *testing.T) {
	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(200, 100)}
	settings := lenientSettings()
	settings.LocationSystemID = systemAmarr

	trips := traderoutes.FindRoutes(orders, testUniverse(), settings)

	if len(trips) != 1 {
		t.Fatalf("trips = %d, want 1", len(trips))
	}
	// Amarr -> Perimeter -> Jita to reach the start, then Jita -> Amarr laden.
	if trips[0].Jumps != 4 {
		t.Errorf("jumps = %d, want 4", trips[0].Jumps)
	}
	if len(trips[0].SecurityPath) != 4 {
		t.Errorf("security path hops = %d, want 4", len(trips[0].SecurityPath))
	}
}

func TestFindRoutesSkipsUnprofitablePairs(t *testing.T) {
	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(101, 100)}
	settings := lenientSettings()
	settings.MinBaseProfit = 500_000

	if trips := traderoutes.FindRoutes(orders, testUniverse(), settings); len(trips) != 0 {
		t.Errorf("trips = %d, want 0", len(trips))
	}
}

func TestFindRoutesSkipsUnreachableSystems(t *testing.T) {
	universe := testUniverse()
	universe.Jumps = nil

	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(200, 100)}

	if trips := traderoutes.FindRoutes(orders, universe, lenientSettings()); len(trips) != 0 {
		t.Errorf("trips = %d, want 0", len(trips))
	}
}

func TestFindRoutesSkipsOrdersAtUnknownStations(t *testing.T) {
	sell := sellOrder(100, 100)
	sell.StationID = 1_000_000_000 // player structure, absent from the SDE
	orders := []snapshots.Order{sell, buyOrder(200, 100)}

	if trips := traderoutes.FindRoutes(orders, testUniverse(), lenientSettings()); len(trips) != 0 {
		t.Errorf("trips = %d, want 0", len(trips))
	}
}

func TestFindRoutesSkipsContraband(t *testing.T) {
	universe := testUniverse()
	universe.Contraband[typeWidget] = true
	settings := lenientSettings()
	settings.IgnoreContraband = true

	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(200, 100)}

	if trips := traderoutes.FindRoutes(orders, universe, settings); len(trips) != 0 {
		t.Errorf("trips = %d, want 0", len(trips))
	}
}

func TestHighSecRoutingAvoidsLowSecurity(t *testing.T) {
	universe := testUniverse()
	universe.Systems = append(universe.Systems, sde.SolarSystem{
		ID: 30000002, RegionID: 10000043, Name: "Deep Lowsec", Security: 0.1,
	})
	universe.Stations = append(universe.Stations, sde.Station{
		ID: 60000001, SystemID: 30000002, RegionID: 10000043, Name: "Lowsec Outpost", Security: 0.1,
	})
	// The only path to the outpost crosses low security.
	universe.Jumps = []sde.Jump{
		{FromSystemID: systemJita, ToSystemID: systemLowSec},
		{FromSystemID: systemLowSec, ToSystemID: systemJita},
		{FromSystemID: systemLowSec, ToSystemID: 30000002},
		{FromSystemID: 30000002, ToSystemID: systemLowSec},
	}

	sell := sellOrder(100, 100)
	buy := buyOrder(200, 100)
	buy.StationID = 60000001

	settings := lenientSettings()
	settings.HighSecOnly = true
	if trips := traderoutes.FindRoutes([]snapshots.Order{sell, buy}, universe, settings); len(trips) != 0 {
		t.Errorf("highsec trips = %d, want 0", len(trips))
	}

	settings.HighSecOnly = false
	if trips := traderoutes.FindRoutes([]snapshots.Order{sell, buy}, universe, settings); len(trips) != 1 {
		t.Errorf("open trips = %d, want 1", len(trips))
	}
}

func TestFillRespectsCapitalAndHold(t *testing.T) {
	orders := []snapshots.Order{sellOrder(100, 100), buyOrder(200, 100)}
	settings := lenientSettings()
	settings.Capital = 5_000 // half the full cost
	settings.MinFillerProfit = 0

	trips := traderoutes.FindRoutes(orders, testUniverse(), settings)

	if len(trips) != 1 {
		t.Fatalf("trips = %d, want 1", len(trips))
	}
	if trips[0].Transactions[0].Quantity != 50 {
		t.Errorf("quantity = %d, want 50", trips[0].Transactions[0].Quantity)
	}
}

func TestFillHonorsMinimumVolumes(t *testing.T) {
	// Capital for 50 of 100 units, minimum 10: the remainder stays above
	// the minimum, so the partial fill commits.
	smallMin := buyOrder(200, 100)
	smallMin.MinVolume = 10
	settings := lenientSettings()
	settings.Capital = 5_000
	trips := traderoutes.FindRoutes([]snapshots.Order{sellOrder(100, 100), smallMin}, testUniverse(), settings)
	if len(trips) != 1 || trips[0].Transactions[0].Quantity != 50 {
		t.Fatalf("trips = %+v, want one of quantity 50", trips)
	}

	// Capital for 90 units strands 10 below the 60 minimum: undone entirely.
	bigMin := buyOrder(200, 100)
	bigMin.MinVolume = 60
	settings.Capital = 9_000
	if trips := traderoutes.FindRoutes([]snapshots.Order{sellOrder(100, 100), bigMin}, testUniverse(), settings); len(trips) != 0 {
		t.Errorf("trips = %d, want 0", len(trips))
	}
}

func TestTaxRate(t *testing.T) {
	if got := traderoutes.TaxRate(0); got != 0.02 {
		t.Errorf("TaxRate(0) = %v, want 0.02", got)
	}
	if got := traderoutes.TaxRate(5); got != 0.01 {
		t.Errorf("TaxRate(5) = %v, want 0.01", got)
	}
}

func TestGraphFindsShortestRoutes(t *testing.T) {
	graph := traderoutes.NewGraph(testUniverse(), false)

	route := graph.FindRoute(systemJita, systemAmarr)
	if len(route) != 2 || route[0] != systemPerimeter || route[1] != systemAmarr {
		t.Errorf("route = %v, want [perimeter amarr]", route)
	}

	if route := graph.FindRoute(systemJita, systemJita); len(route) != 0 {
		t.Errorf("same-system route = %v, want empty", route)
	}

	if route := graph.FindRoute(systemJita, 999); route != nil {
		t.Errorf("unknown route = %v, want nil", route)
	}
}
