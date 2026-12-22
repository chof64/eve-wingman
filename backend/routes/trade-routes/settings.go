package traderoutes

// JitaSystemID is the default fallback location (Jita IV-4) when the
// player's live location is unknown.
const JitaSystemID = 30000142

// HighSecThreshold is the lowest security status that still counts as
// high security space.
const HighSecThreshold = 0.5

// Settings tunes route finding to one ship, wallet, and risk appetite.
type Settings struct {
	MinBaseProfit         float64 `json:"min_base_profit"`
	MinFillerProfit       float64 `json:"min_filler_profit"`
	MinProfitPerJump      float64 `json:"min_profit_per_jump"`
	Capital               float64 `json:"capital"`
	MaxCargo              float64 `json:"max_cargo"`
	AccountingSkill       int     `json:"accounting_skill"`
	LocationSystemID      int     `json:"location_system_id"`
	HighSecOnly           bool    `json:"high_sec_only"`
	IgnoreNullSecStations bool    `json:"ignore_null_sec_stations"`
	IgnoreContraband      bool    `json:"ignore_contraband"`
	Limit                 int     `json:"limit"`
}

// DefaultSettings returns the classic opportune-trader starting point:
// a half-billion ISK wallet and a freighter-scale hold in high security.
func DefaultSettings() Settings {
	return Settings{
		MinBaseProfit:         500_000,
		MinFillerProfit:       100_000,
		MinProfitPerJump:      900_000,
		Capital:               500_000_000,
		MaxCargo:              12_582,
		AccountingSkill:       5,
		LocationSystemID:      JitaSystemID,
		HighSecOnly:           true,
		IgnoreNullSecStations: true,
		IgnoreContraband:      true,
		Limit:                 25,
	}
}

// TaxRate returns the sales tax on resale proceeds: 2% base, reduced 10%
// per Accounting skill level.
func TaxRate(accountingSkill int) float64 {
	const base = 0.02
	const reduction = 0.1

	return base - base*(float64(accountingSkill)*reduction)
}
