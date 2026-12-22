import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { ApiError, api } from '../../shared/api/client'
import type { TradeSettings } from '../../shared/api/types'
import { Results } from './results'
import { SettingsSection, loadSettings, saveSettings } from './settings'

export function TradeFinder() {
  const queryClient = useQueryClient()
  const [preset, setPreset] = useState('hubs-main')
  const [settings, setSettings] = useState<TradeSettings>(loadSettings)
  const [showSettings, setShowSettings] = useState(false)

  useEffect(() => {
    saveSettings(settings)
  }, [settings])

  const sde = useQuery({ queryKey: ['sde'], queryFn: api.sdeStatus })
  const presets = useQuery({ queryKey: ['presets'], queryFn: api.regionPresets })

  const snapshots = useMutation({
    mutationFn: () => api.storeSnapshots({ preset }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['sde'] }),
  })

  const routes = useMutation({
    mutationFn: () => api.storeTradeRoutes({ preset, settings }),
  })

  const setNumber = (key: keyof TradeSettings, raw: string) => {
    const value = Number(raw)
    if (!Number.isFinite(value)) return
    setSettings((current) => ({ ...current, [key]: value }))
  }

  const setToggle = (key: keyof TradeSettings, value: boolean) => {
    setSettings((current) => ({ ...current, [key]: value }))
  }

  return (
    <div className="finder">
      <section className="toolbar card">
        <div className="toolbar-row">
          <label className="field">
            <span>Region preset</span>
            <select value={preset} onChange={(event) => setPreset(event.target.value)}>
              {(presets.data?.presets ?? []).map((option) => (
                <option key={option.name} value={option.name}>
                  {option.label}
                </option>
              ))}
            </select>
          </label>
          <div className="toolbar-actions">
            <button
              type="button"
              onClick={() => snapshots.mutate()}
              disabled={snapshots.isPending || !sde.data?.imported}
            >
              {snapshots.isPending ? 'Fetching…' : 'Fetch Data'}
            </button>
            <button
              type="button"
              className="primary"
              onClick={() => routes.mutate()}
              disabled={routes.isPending || !sde.data?.imported}
            >
              {routes.isPending ? 'Calculating…' : 'Find Routes'}
            </button>
            <button type="button" className="ghost" onClick={() => setShowSettings((show) => !show)}>
              {showSettings ? 'Hide settings' : 'Settings'}
            </button>
          </div>
        </div>
        {sde.data && !sde.data.imported && (
          <p className="notice">
            Static data isn't imported yet. Run{' '}
            <code>cd backend && go run . eve:sde-import /path/to/sqlite-latest.sqlite</code> with a Fuzzwork SDE
            dump, then fetch market data.
          </p>
        )}
        <MutationError error={snapshots.error} />
        <MutationError error={routes.error} />
      </section>

      {showSettings && <SettingsSection settings={settings} setNumber={setNumber} setToggle={setToggle} />}

      <Results response={routes.data ?? null} snapshots={snapshots.data?.snapshots} />
    </div>
  )
}

function MutationError({ error }: { error: Error | null }) {
  if (!error) return null
  const detail = error instanceof ApiError ? error.message : error.message
  return <p className="error">{detail}</p>
}
