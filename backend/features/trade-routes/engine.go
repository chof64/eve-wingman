package traderoutes

import (
	"cmp"
	"slices"
	"time"

	"github.com/chof64/eve-wingman/features/market-snapshots"
	"github.com/chof64/eve-wingman/features/sde"
)

// FindRoutes ranks the profitable hauls hidden in market orders. Orders at
// stations outside the SDE (like player structures) are skipped, since no
// route or security data exists for them.
func FindRoutes(orders []snapshots.Order, data *sde.Data, settings Settings) []Trip {
	enriched := enrich(orders, data, settings)
	if len(enriched) == 0 {
		return nil
	}

	graph := NewGraph(data, settings.HighSecOnly)
	tax := TaxRate(settings.AccountingSkill)

	candidates := scan(enriched, graph, settings, tax)
	if len(candidates) == 0 {
		return nil
	}

	trips := assemble(candidates, data, graph, settings, tax)

	slices.SortFunc(trips, func(a, b Trip) int {
		return cmp.Or(
			cmp.Compare(b.ProfitPerJump, a.ProfitPerJump),
			cmp.Compare(b.Profit, a.Profit),
			cmp.Compare(a.FromStationID, b.FromStationID),
			cmp.Compare(a.ToStationID, b.ToStationID),
		)
	})

	if settings.Limit > 0 && len(trips) > settings.Limit {
		trips = trips[:settings.Limit]
	}

	return trips
}

func enrich(orders []snapshots.Order, data *sde.Data, settings Settings) []snapshots.Order {
	stations := make(map[int64]sde.Station, len(data.Stations))
	for _, station := range data.Stations {
		stations[station.ID] = station
	}
	types := make(map[int]sde.Type, len(data.Types))
	for _, typ := range data.Types {
		types[typ.ID] = typ
	}

	enriched := make([]snapshots.Order, 0, len(orders))
	for _, order := range orders {
		station, ok := stations[order.StationID]
		if !ok {
			continue
		}
		typ, ok := types[order.TypeID]
		if !ok {
			continue
		}
		if settings.IgnoreNullSecStations && station.Security <= 0 {
			continue
		}
		if settings.IgnoreContraband && data.Contraband[order.TypeID] {
			continue
		}

		order.SystemID = station.SystemID
		order.StationName = station.Name
		order.StationSecurity = station.Security
		order.RegionID = station.RegionID
		order.TypeName = typ.Name
		order.TypeVolume = typ.Volume
		enriched = append(enriched, order)
	}

	return enriched
}

func scan(orders []snapshots.Order, graph *Graph, settings Settings, tax float64) []Transaction {
	byType := make(map[int][]snapshots.Order)
	for _, order := range orders {
		byType[order.TypeID] = append(byType[order.TypeID], order)
	}

	var candidates []Transaction
	for _, group := range byType {
		var sells, buys []snapshots.Order
		for _, order := range group {
			if order.IsBuy {
				buys = append(buys, order)
			} else {
				sells = append(sells, order)
			}
		}

		for _, sell := range sells {
			if settings.HighSecOnly && sell.StationSecurity < HighSecThreshold {
				continue
			}
			for _, buy := range buys {
				if sell.Price >= buy.Price {
					continue
				}
				quantity := min(buy.VolumeRemaining, sell.VolumeRemaining)
				if quantity <= 0 {
					continue
				}

				tx := newTransaction(sell, buy, quantity, nil, tax)
				if tx.Profit < settings.MinBaseProfit {
					continue
				}

				route := graph.FindRoute(sell.SystemID, buy.SystemID)
				if route == nil {
					continue
				}
				tx.Waypoints = route
				tx.Jumps = len(route)
				tx.ProfitPerJump = profitPerJump(tx.Profit, tx.Jumps)

				if tx.ProfitPerJump >= settings.MinProfitPerJump {
					candidates = append(candidates, tx)
				}
			}
		}
	}

	return candidates
}

func assemble(candidates []Transaction, data *sde.Data, graph *Graph, settings Settings, tax float64) []Trip {
	type stationPair struct{ from, to int64 }
	groups := make(map[stationPair][]Transaction)
	for _, tx := range candidates {
		pair := stationPair{tx.SellOrder.StationID, tx.BuyOrder.StationID}
		groups[pair] = append(groups[pair], tx)
	}

	var trips []Trip
	for _, group := range groups {
		slices.SortFunc(group, func(a, b Transaction) int {
			return cmp.Or(
				cmp.Compare(b.Profit, a.Profit),
				cmp.Compare(b.Quantity, a.Quantity),
				cmp.Compare(a.SellOrder.OrderID, b.SellOrder.OrderID),
				cmp.Compare(a.BuyOrder.OrderID, b.BuyOrder.OrderID),
			)
		})

		selected := fill(group, settings, tax)
		if len(selected) == 0 {
			continue
		}

		leg := group[0].Waypoints
		route := graph.FindRoute(settings.LocationSystemID, selected[0].SellOrder.SystemID)
		if route == nil {
			continue
		}

		trip := Trip{
			Transactions:  selected,
			RouteToStart:  route,
			TradeLeg:      leg,
			FromStationID: selected[0].SellOrder.StationID,
			FromStation:   selected[0].SellOrder.StationName,
			ToStationID:   selected[0].BuyOrder.StationID,
			ToStation:     selected[0].BuyOrder.StationName,
			ComputedAt:    time.Now().UTC(),
		}
		for _, tx := range selected {
			trip.Profit += tx.Profit
			trip.Cost += tx.Cost
			trip.Weight += tx.Weight
		}
		trip.Jumps = len(route) + len(leg)
		trip.ProfitPerJump = profitPerJump(trip.Profit, trip.Jumps)
		if trip.ProfitPerJump < settings.MinProfitPerJump {
			continue
		}

		trip.SecurityPath = path(data, append(slices.Clone(route), leg...))
		trips = append(trips, trip)
	}

	return trips
}

// fill packs one station pair's candidates into the wallet and hold,
// working through each item from the priciest buy order down.
func fill(group []Transaction, settings Settings, tax float64) []Transaction {
	waypoints := group[0].Waypoints
	isk := settings.Capital
	vol := settings.MaxCargo

	var selected []Transaction
	for _, typeID := range distinctTypes(group) {
		buys := distinctBuys(group, typeID)
		sells := distinctSells(group, typeID)

		remaining := make(map[int64]int, len(sells))
		for _, sell := range sells {
			remaining[sell.OrderID] = sell.VolumeRemaining
		}

		for _, buy := range buys {
			toFill := max(buy.MinVolume, buy.VolumeRemaining)
			if toFill <= 0 {
				continue
			}

			var staged []Transaction
			for _, sell := range sells {
				if remaining[sell.OrderID] <= 0 || sell.Price <= 0 {
					continue
				}

				quantity := min(remaining[sell.OrderID], toFill)
				tx := newTransaction(sell, buy, quantity, waypoints, tax)
				if tx.Cost <= isk && tx.Weight <= vol {
					toFill -= tx.Quantity
					isk -= tx.Cost
					vol -= tx.Weight
					staged = append(staged, tx)
				} else if part := partialFill(sell, buy, waypoints, tax, isk, vol, settings.MinFillerProfit); part != nil {
					toFill -= part.Quantity
					isk -= part.Cost
					vol -= part.Weight
					staged = append(staged, *part)
				}

				if toFill == 0 {
					break
				}
			}

			if toFill == 0 || toFill > buy.MinVolume {
				selected = append(selected, staged...)
				for _, tx := range staged {
					remaining[tx.SellOrder.OrderID] -= tx.Quantity
				}
			} else {
				for _, tx := range staged {
					isk += tx.Cost
					vol += tx.Weight
				}
			}
		}
	}

	return selected
}

// partialFill squeezes what still fits of one sell order into the remaining
// wallet and hold, keeping the result only when it clears the filler bar.
func partialFill(sell, buy snapshots.Order, waypoints []int, tax, isk, vol, minProfit float64) *Transaction {
	fitByPrice := int(isk / sell.Price)
	fitByVolume := fitByPrice
	if sell.TypeVolume > 0 {
		fitByVolume = int(vol / sell.TypeVolume)
	}
	quantity := min(fitByPrice, fitByVolume)
	if quantity <= 0 {
		return nil
	}

	tx := newTransaction(sell, buy, quantity, waypoints, tax)
	if tx.Profit <= minProfit {
		return nil
	}

	return &tx
}

func newTransaction(sell, buy snapshots.Order, quantity int, waypoints []int, tax float64) Transaction {
	cost := sell.Price * float64(quantity)
	proceeds := buy.Price * float64(quantity)
	profit := proceeds - proceeds*tax - cost
	weight := sell.TypeVolume * float64(quantity)

	return Transaction{
		SellOrder:     sell,
		BuyOrder:      buy,
		Quantity:      quantity,
		Profit:        profit,
		Cost:          cost,
		Weight:        weight,
		Jumps:         len(waypoints),
		ProfitPerJump: profitPerJump(profit, len(waypoints)),
		Waypoints:     waypoints,
	}
}

func profitPerJump(profit float64, jumps int) float64 {
	if jumps == 0 {
		return profit
	}

	return profit / float64(jumps)
}

func distinctTypes(group []Transaction) []int {
	var ids []int
	seen := make(map[int]bool)
	for _, tx := range group {
		if !seen[tx.SellOrder.TypeID] {
			seen[tx.SellOrder.TypeID] = true
			ids = append(ids, tx.SellOrder.TypeID)
		}
	}

	return ids
}

func distinctBuys(group []Transaction, typeID int) []snapshots.Order {
	seen := make(map[int64]bool)
	var buys []snapshots.Order
	for _, tx := range group {
		if tx.BuyOrder.TypeID != typeID || seen[tx.BuyOrder.OrderID] {
			continue
		}
		seen[tx.BuyOrder.OrderID] = true
		buys = append(buys, tx.BuyOrder)
	}
	slices.SortFunc(buys, func(a, b snapshots.Order) int {
		return cmp.Or(cmp.Compare(b.Price, a.Price), cmp.Compare(a.OrderID, b.OrderID))
	})

	return buys
}

func distinctSells(group []Transaction, typeID int) []snapshots.Order {
	seen := make(map[int64]bool)
	var sells []snapshots.Order
	for _, tx := range group {
		if tx.SellOrder.TypeID != typeID || seen[tx.SellOrder.OrderID] {
			continue
		}
		seen[tx.SellOrder.OrderID] = true
		sells = append(sells, tx.SellOrder)
	}
	slices.SortFunc(sells, func(a, b snapshots.Order) int {
		return cmp.Or(cmp.Compare(a.Price, b.Price), cmp.Compare(a.OrderID, b.OrderID))
	})

	return sells
}

func path(data *sde.Data, systems []int) []PathSystem {
	names := make(map[int]sde.SolarSystem, len(data.Systems))
	for _, system := range data.Systems {
		names[system.ID] = system
	}

	legs := make([]PathSystem, 0, len(systems))
	for _, id := range systems {
		system := names[id]
		legs = append(legs, PathSystem{ID: id, Name: system.Name, Security: system.Security})
	}

	return legs
}
