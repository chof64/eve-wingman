export interface RegionPreset {
  name: string
  label: string
  regions?: number[]
  all_k_space?: boolean
}

export interface TradeSettings {
  min_base_profit: number
  min_filler_profit: number
  min_profit_per_jump: number
  capital: number
  max_cargo: number
  accounting_skill: number
  location_system_id: number
  high_sec_only: boolean
  ignore_null_sec_stations: boolean
  ignore_contraband: boolean
  limit: number
}

export interface MarketOrder {
  order_id: number
  region_id: number
  type_id: number
  type_name: string
  type_volume: number
  system_id: number
  station_id: number
  station_name: string
  station_security: number
  price: number
  volume_remaining: number
  volume_total: number
  min_volume: number
  is_buy: boolean
}

export interface Transaction {
  sell_order: MarketOrder
  buy_order: MarketOrder
  quantity: number
  profit: number
  cost: number
  weight: number
  jumps: number
  profit_per_jump: number
  waypoints: number[]
}

export interface PathSystem {
  id: number
  name: string
  security: number
}

export interface Trip {
  transactions: Transaction[]
  route_to_start: number[]
  trade_leg: number[]
  security_path: PathSystem[]
  from_station_id: number
  from_station: string
  to_station_id: number
  to_station: string
  jumps: number
  profit: number
  profit_per_jump: number
  cost: number
  weight: number
  computed_at: string
}

export interface Snapshot {
  region_id: number
  orders: number
  fetched_at: string | null
}

export interface TradeRoutesResponse {
  trips: Trip[]
  regions: number[]
  snapshots: Snapshot[]
  settings: TradeSettings
}

export interface SdeStatus {
  imported: boolean
  counts: Record<string, number>
}
