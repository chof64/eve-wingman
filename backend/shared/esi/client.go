// Package esi reads live market data from EVE Online's ESI API.
package esi

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
)

// DefaultBase is the ESI base URL used when EVE_ESI_BASE is unset.
const DefaultBase = "https://esi.evetech.net/latest"

// pageConcurrency caps simultaneous ESI page requests so bulk region
// fetches stay comfortably inside ESI's rate limits.
const pageConcurrency = 8

// Client fetches ESI resources. Build it once in services and share it;
// requests take their context from the caller.
type Client struct {
	client *httpclient.Client
}

// NewClient builds a client for an ESI base URL, defaulting to DefaultBase
// when base is empty.
func NewClient(base string) *Client {
	if base == "" {
		base = DefaultBase
	}

	return &Client{
		client: httpclient.BaseURL(base).
			AcceptJSON().
			UserAgent("eve-wingman (https://github.com/chof64/eve-wingman)").
			Timeout(30*time.Second).
			Retry(3, time.Second, 2*time.Second, 4*time.Second),
	}
}

// Order mirrors one ESI market order. Price and Range follow ESI's shapes:
// price is a float, and range is an enum string or a jump count.
type Order struct {
	Duration        int        `json:"duration"`
	IsBuy           bool       `json:"is_buy_order"`
	Issued          time.Time  `json:"issued"`
	LocationID      int64      `json:"location_id"`
	MinVolume       int        `json:"min_volume"`
	OrderID         int64      `json:"order_id"`
	Price           float64    `json:"price"`
	Range           OrderRange `json:"range"`
	SystemID        int        `json:"system_id"`
	TypeID          int        `json:"type_id"`
	VolumeRemaining int        `json:"volume_remain"`
	VolumeTotal     int        `json:"volume_total"`
}

// OrderRange holds an ESI order range, which arrives either as a word
// ("station", "solarsystem", "region") or as a jump count.
type OrderRange string

// UnmarshalJSON accepts both ESI range shapes.
func (r *OrderRange) UnmarshalJSON(data []byte) error {
	var word string
	if err := json.Unmarshal(data, &word); err == nil {
		*r = OrderRange(word)
		return nil
	}

	var jumps int
	if err := json.Unmarshal(data, &jumps); err != nil {
		return fmt.Errorf("esi: invalid order range %s", data)
	}
	*r = OrderRange(strconv.Itoa(jumps))

	return nil
}

// RegionOrders fetches every market order in a region, following ESI's
// pages concurrently.
func (c *Client) RegionOrders(ctx context.Context, regionID int) ([]Order, error) {
	first, pages, err := c.ordersPage(ctx, regionID, 1)
	if err != nil {
		return nil, err
	}
	if pages <= 1 {
		return first, nil
	}

	rest := make([]int, 0, pages-1)
	for page := 2; page <= pages; page++ {
		rest = append(rest, page)
	}

	paged, err := task.Map(ctx, rest, pageConcurrency, func(ctx context.Context, page int) ([]Order, error) {
		orders, _, err := c.ordersPage(ctx, regionID, page)
		return orders, err
	})
	if err != nil {
		return nil, err
	}

	orders := first
	for _, page := range paged {
		orders = append(orders, page...)
	}

	return orders, nil
}

func (c *Client) ordersPage(ctx context.Context, regionID, page int) ([]Order, int, error) {
	res, err := c.client.
		QueryParam("page", strconv.Itoa(page)).
		Get(ctx, fmt.Sprintf("/markets/%d/orders/", regionID))
	if err != nil {
		return nil, 0, fmt.Errorf("esi: fetching region %d page %d: %w", regionID, page, err)
	}
	if res.Failed() {
		return nil, 0, fmt.Errorf("esi: fetching region %d page %d: status %d", regionID, page, res.Status)
	}

	var orders []Order
	if err := json.Unmarshal(res.Body, &orders); err != nil {
		return nil, 0, fmt.Errorf("esi: decoding region %d page %d: %w", regionID, page, err)
	}

	pages := 1
	if raw := res.Header.Get("X-Pages"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			pages = parsed
		}
	}

	return orders, pages, nil
}
