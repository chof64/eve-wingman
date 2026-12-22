package feature_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"github.com/chof64/eve-wingman/features/sde"
	"github.com/chof64/eve-wingman/tests"

	_ "modernc.org/sqlite"
)

const (
	testSystemJita      = 30000142
	testSystemPerimeter = 30000144
	testSystemAmarr     = 30002187

	testStationJita  = 60003760
	testStationAmarr = 60008494

	testTypeWidget = 99999
)

func seedUniverse(t *testing.T, ctx context.Context) {
	t.Helper()

	seed := func(table string, rows ...db.Values) {
		t.Helper()
		if err := db.Table(table).Insert(ctx, rows...); err != nil {
			t.Fatalf("seeding %s: %v", table, err)
		}
	}

	seed("eve_regions",
		db.Values{"id": 10000002, "name": "The Forge"},
		db.Values{"id": 10000043, "name": "Domain"},
	)
	seed("eve_solar_systems",
		db.Values{"id": testSystemJita, "region_id": 10000002, "name": "Jita", "security": 0.9},
		db.Values{"id": testSystemPerimeter, "region_id": 10000002, "name": "Perimeter", "security": 0.9},
		db.Values{"id": testSystemAmarr, "region_id": 10000043, "name": "Amarr", "security": 1.0},
	)
	seed("eve_solar_system_jumps",
		db.Values{"from_system_id": testSystemJita, "to_system_id": testSystemPerimeter},
		db.Values{"from_system_id": testSystemPerimeter, "to_system_id": testSystemJita},
		db.Values{"from_system_id": testSystemPerimeter, "to_system_id": testSystemAmarr},
		db.Values{"from_system_id": testSystemAmarr, "to_system_id": testSystemPerimeter},
	)
	seed("eve_stations",
		db.Values{"id": testStationJita, "system_id": testSystemJita, "region_id": 10000002, "name": "Jita IV-4", "security": 0.9},
		db.Values{"id": testStationAmarr, "system_id": testSystemAmarr, "region_id": 10000043, "name": "Amarr VIII", "security": 1.0},
	)
	seed("eve_types",
		db.Values{"id": testTypeWidget, "name": "Widget", "volume": 10.0},
	)
}

// fakeMarketOrders answers ESI market order pages from one order list per
// region, returning the number of ESI requests the application sent.
func fakeMarketOrders(t *testing.T, client interface {
	Context() context.Context
}, pages map[int][]map[string]any,
) *atomic.Int64 {
	t.Helper()

	var calls atomic.Int64
	httpclienttest.New(client).
		PreventStrayRequests().
		Respond("esi.evetech.net/*", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			calls.Add(1)

			parsed, err := url.Parse(req.URL)
			if err != nil {
				t.Errorf("parsing faked ESI URL %q: %v", req.URL, err)
				return httpclienttest.Status(http.StatusBadRequest)
			}
			segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
			region, err := strconv.Atoi(segments[len(segments)-2])
			if err != nil {
				t.Errorf("parsing faked ESI region from %q: %v", req.URL, err)
				return httpclienttest.Status(http.StatusBadRequest)
			}

			page, _ := strconv.Atoi(parsed.Query().Get("page"))
			if page < 1 {
				page = 1
			}

			orders, ok := pages[region]
			if !ok {
				return httpclienttest.JSON([]map[string]any{}).WithHeader("X-Pages", "1")
			}
			if page > 1 {
				return httpclienttest.JSON([]map[string]any{}).WithHeader("X-Pages", "1")
			}

			return httpclienttest.JSON(orders).WithHeader("X-Pages", "1")
		}))

	return &calls
}

func esiOrder(orderID int64, station int64, system, region int, price float64, remaining int, isBuy bool) map[string]any {
	return map[string]any{
		"duration":      90,
		"is_buy_order":  isBuy,
		"issued":        "2026-12-21T00:00:00Z",
		"location_id":   station,
		"min_volume":    1,
		"order_id":      orderID,
		"price":         price,
		"range":         "region",
		"system_id":     system,
		"type_id":       testTypeWidget,
		"volume_remain": remaining,
		"volume_total":  remaining,
	}
}

func lenientTradeRequest(regions []int) map[string]any {
	return map[string]any{
		"regions": regions,
		"settings": map[string]any{
			"min_base_profit":          1,
			"min_profit_per_jump":      1,
			"min_filler_profit":        1,
			"location_system_id":       testSystemJita,
			"high_sec_only":            false,
			"ignore_null_sec_stations": false,
			"ignore_contraband":        false,
		},
	}
}

func TestSDEStatusReportsAnEmptyDatabase(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/eve/sde").
		AssertOK().
		AssertJSONPath("imported", false).
		AssertJSONPath("counts.eve_regions", 0)
}

func TestRegionPresetsList(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	res := client.GetJSON("/api/eve/region-presets").AssertOK()
	res.AssertJSONCount("presets", 3)
	res.AssertJSONPath("presets.0.name", "hubs-main")
	res.AssertJSONPath("presets.2.name", "all")
	res.AssertJSONCount("presets.2.regions", 2)
}

func TestSDEImportLoadsADump(t *testing.T) {
	client := tests.New(t)
	dump := filepath.Join(t.TempDir(), "sde.sqlite")

	database, err := sql.Open("sqlite", dump)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	statements := []string{
		`create table mapRegions (regionID integer, regionName varchar(100))`,
		`insert into mapRegions values (10000002, 'The Forge')`,
		`create table mapSolarSystems (solarSystemID integer, regionID integer, solarSystemName varchar(100), security float)`,
		`insert into mapSolarSystems values (30000142, 10000002, 'Jita', 0.9)`,
		`create table mapSolarSystemJumps (fromSolarSystemID integer, toSolarSystemID integer)`,
		`insert into mapSolarSystemJumps values (30000142, 30000144)`,
		`create table staStations (stationID integer, solarSystemID integer, regionID integer, stationName varchar(100))`,
		`insert into staStations values (60003760, 30000142, 10000002, 'Jita IV-4')`,
		`create table invTypes (typeID integer, typeName varchar(100), volume float)`,
		`insert into invTypes values (34, 'Tritanium', 0.01)`,
		`create table invContrabandTypes (factionID integer, typeID integer)`,
		`insert into invContrabandTypes values (500001, 34)`,
	}
	for _, statement := range statements {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("preparing dump: %v", err)
		}
	}
	database.Close()

	counts, err := sde.Import(client.Context(), dump, nil)
	if err != nil {
		t.Fatal(err)
	}
	if counts["eve_regions"] != 1 || counts["eve_types"] != 1 {
		t.Errorf("counts = %v", counts)
	}

	client.GetJSON("/api/eve/sde").
		AssertOK().
		AssertJSONPath("imported", true).
		AssertJSONPath("counts.eve_regions", 1).
		AssertJSONPath("counts.eve_contraband_types", 1)
}

func TestTradeRoutesFindTripsFromLiveOrders(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	fakeMarketOrders(t, client, map[int][]map[string]any{
		10000002: {esiOrder(1, testStationJita, testSystemJita, 10000002, 100, 100, false)},
		10000043: {esiOrder(2, testStationAmarr, testSystemAmarr, 10000043, 200, 100, true)},
	})

	res := client.PostJSON("/api/eve/trade-routes", lenientTradeRequest([]int{10000002, 10000043})).AssertOK()
	res.AssertJSONCount("trips", 1)
	res.AssertJSONPath("trips.0.profit", 9800.0)
	res.AssertJSONPath("trips.0.jumps", 2)
	res.AssertJSONPath("trips.0.from_station", "Jita IV-4")
	res.AssertJSONPath("trips.0.to_station", "Amarr VIII")
	res.AssertJSONCount("snapshots", 2)
}

func TestTradeRoutesReuseFreshSnapshots(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	calls := fakeMarketOrders(t, client, map[int][]map[string]any{
		10000002: {esiOrder(1, testStationJita, testSystemJita, 10000002, 100, 100, false)},
		10000043: {esiOrder(2, testStationAmarr, testSystemAmarr, 10000043, 200, 100, true)},
	})

	request := lenientTradeRequest([]int{10000002, 10000043})
	client.PostJSON("/api/eve/trade-routes", request).AssertOK()
	client.PostJSON("/api/eve/trade-routes", request).AssertOK()

	if got := calls.Load(); got != 2 {
		t.Errorf("ESI requests = %d, want 2 (one fetch per region, then cached)", got)
	}
}

func TestTradeRoutesNeedStaticData(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/eve/trade-routes", lenientTradeRequest([]int{10000002})).
		AssertStatus(http.StatusUnprocessableEntity)
}

func TestTradeRoutesValidateInput(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	preset := "hubs-main"
	// A preset and explicit regions together are rejected.
	client.PostJSON("/api/eve/trade-routes", map[string]any{
		"preset":  preset,
		"regions": []int{10000002},
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Unknown presets are rejected.
	client.PostJSON("/api/eve/trade-routes", map[string]any{"preset": "nope"}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Unknown regions are rejected.
	client.PostJSON("/api/eve/trade-routes", map[string]any{"regions": []int{1}}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Settings ranges are enforced.
	client.PostJSON("/api/eve/trade-routes", map[string]any{
		"regions":  []int{10000002},
		"settings": map[string]any{"accounting_skill": 9},
	}).AssertStatus(http.StatusUnprocessableEntity)
}

func TestMarketSnapshotsStore(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	fakeMarketOrders(t, client, map[int][]map[string]any{
		10000002: {esiOrder(1, testStationJita, testSystemJita, 10000002, 100, 100, false)},
	})

	res := client.PostJSON("/api/eve/market-snapshots", map[string]any{
		"regions": []int{10000002},
	}).AssertOK()
	res.AssertJSONCount("snapshots", 1)
	res.AssertJSONPath("snapshots.0.region_id", 10000002)
	res.AssertJSONPath("snapshots.0.orders", 1)

	stored, err := db.Table("eve_market_orders").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored != 1 {
		t.Errorf("stored orders = %d, want 1", stored)
	}
}

func TestTradeRoutesAcceptPresets(t *testing.T) {
	client := tests.New(t)
	seedUniverse(t, client.Context())

	// Empty markets everywhere: the preset resolves and fetches, but no
	// trips exist.
	fakeMarketOrders(t, client, map[int][]map[string]any{})

	res := client.PostJSON("/api/eve/trade-routes", map[string]any{
		"preset":   "hubs-main",
		"settings": lenientTradeRequest(nil)["settings"],
	}).AssertOK()
	res.AssertJSONCount("trips", 0)
	res.AssertJSONCount("snapshots", 4)
}
