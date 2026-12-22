// Package traderoutes finds profitable EVE Online haulage routes: it pairs
// cheap sell orders with expensive buy orders, packs them into cargo- and
// capital-limited trips, and ranks the trips by profit per jump.
package traderoutes

import (
	"fmt"
	"time"

	"github.com/chof64/eve-wingman/features/market-snapshots"
)

// Transaction moves one item stack from a sell order into a buy order.
type Transaction struct {
	SellOrder     snapshots.Order `json:"sell_order"`
	BuyOrder      snapshots.Order `json:"buy_order"`
	Quantity      int             `json:"quantity"`
	Profit        float64         `json:"profit"`
	Cost          float64         `json:"cost"`
	Weight        float64         `json:"weight"`
	Jumps         int             `json:"jumps"`
	ProfitPerJump float64         `json:"profit_per_jump"`
	Waypoints     []int           `json:"waypoints"`
}

// Icon returns the item's inventory icon URL.
func (t Transaction) Icon() string {
	return fmt.Sprintf("https://images.evetech.net/types/%d/icon?size=64", t.SellOrder.TypeID)
}

// Trip is one profitable haul between two stations, possibly bundling many
// transactions that share the route.
type Trip struct {
	Transactions  []Transaction `json:"transactions"`
	RouteToStart  []int         `json:"route_to_start"`
	TradeLeg      []int         `json:"trade_leg"`
	SecurityPath  []PathSystem  `json:"security_path"`
	FromStationID int64         `json:"from_station_id"`
	FromStation   string        `json:"from_station"`
	ToStationID   int64         `json:"to_station_id"`
	ToStation     string        `json:"to_station"`
	Jumps         int           `json:"jumps"`
	Profit        float64       `json:"profit"`
	ProfitPerJump float64       `json:"profit_per_jump"`
	Cost          float64       `json:"cost"`
	Weight        float64       `json:"weight"`
	ComputedAt    time.Time     `json:"computed_at"`
}

// PathSystem annotates one hop of a trip's full route for jump diagrams.
type PathSystem struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Security float64 `json:"security"`
}
