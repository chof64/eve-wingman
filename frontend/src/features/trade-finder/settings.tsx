import type { TradeSettings } from '../../shared/api/types'

export const defaultSettings: TradeSettings = {
  min_base_profit: 500_000,
  min_filler_profit: 100_000,
  min_profit_per_jump: 900_000,
  capital: 500_000_000,
  max_cargo: 12_582,
  accounting_skill: 5,
  location_system_id: 30000142,
  high_sec_only: true,
  ignore_null_sec_stations: true,
  ignore_contraband: true,
  limit: 25,
}

const settingsStorageKey = 'eve-wingman.settings'

export function loadSettings(): TradeSettings {
  try {
    const raw = localStorage.getItem(settingsStorageKey)
    if (!raw) return defaultSettings
    return { ...defaultSettings, ...(JSON.parse(raw) as Partial<TradeSettings>) }
  } catch {
    return defaultSettings
  }
}

export function saveSettings(settings: TradeSettings) {
  localStorage.setItem(settingsStorageKey, JSON.stringify(settings))
}

export function SettingsSection({
  settings,
  setNumber,
  setToggle,
}: {
  settings: TradeSettings
  setNumber: (key: keyof TradeSettings, raw: string) => void
  setToggle: (key: keyof TradeSettings, value: boolean) => void
}) {
  return (
    <section className="card settings">
      <h2>Settings</h2>
      <div className="settings-grid">
        <NumberField
          label="Base profit"
          value={settings.min_base_profit}
          onChange={(value) => setNumber('min_base_profit', value)}
        />
        <NumberField
          label="Filler profit"
          value={settings.min_filler_profit}
          onChange={(value) => setNumber('min_filler_profit', value)}
        />
        <NumberField
          label="Profit / jump"
          value={settings.min_profit_per_jump}
          onChange={(value) => setNumber('min_profit_per_jump', value)}
        />
        <NumberField label="Capital" value={settings.capital} onChange={(value) => setNumber('capital', value)} />
        <NumberField
          label="Cargo (m3)"
          value={settings.max_cargo}
          onChange={(value) => setNumber('max_cargo', value)}
        />
        <NumberField
          label="Accounting (0-5)"
          value={settings.accounting_skill}
          onChange={(value) => setNumber('accounting_skill', value)}
        />
        <NumberField
          label="Location system ID"
          value={settings.location_system_id}
          onChange={(value) => setNumber('location_system_id', value)}
        />
        <NumberField label="Max trips" value={settings.limit} onChange={(value) => setNumber('limit', value)} />
      </div>
      <div className="settings-toggles">
        <Toggle
          label="Highsec routes only"
          checked={settings.high_sec_only}
          onChange={(value) => setToggle('high_sec_only', value)}
        />
        <Toggle
          label="Skip nullsec stations"
          checked={settings.ignore_null_sec_stations}
          onChange={(value) => setToggle('ignore_null_sec_stations', value)}
        />
        <Toggle
          label="Skip contraband"
          checked={settings.ignore_contraband}
          onChange={(value) => setToggle('ignore_contraband', value)}
        />
      </div>
    </section>
  )
}

function NumberField({
  label,
  value,
  onChange,
}: {
  label: string
  value: number
  onChange: (value: string) => void
}) {
  return (
    <label className="field">
      <span>{label}</span>
      <input type="number" value={value} onChange={(event) => onChange(event.target.value)} />
    </label>
  )
}

function Toggle({
  label,
  checked,
  onChange,
}: {
  label: string
  checked: boolean
  onChange: (value: boolean) => void
}) {
  return (
    <label className="toggle">
      <input type="checkbox" checked={checked} onChange={(event) => onChange(event.target.checked)} />
      <span>{label}</span>
    </label>
  )
}
