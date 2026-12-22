package snapshots

// Order is one market order enriched with static data for display and routing.
// The db:"-" fields come from the SDE at calculation time, not from storage.
type Order struct {
	OrderID         int64   `json:"order_id"`
	RegionID        int     `json:"region_id"`
	TypeID          int     `json:"type_id"`
	TypeName        string  `json:"type_name" db:"-"`
	TypeVolume      float64 `json:"type_volume" db:"-"`
	SystemID        int     `json:"system_id"`
	StationID       int64   `json:"station_id"`
	StationName     string  `json:"station_name" db:"-"`
	StationSecurity float64 `json:"station_security" db:"-"`
	Price           float64 `json:"price"`
	VolumeRemaining int     `json:"volume_remaining"`
	VolumeTotal     int     `json:"volume_total"`
	MinVolume       int     `json:"min_volume"`
	IsBuy           bool    `json:"is_buy"`
}
