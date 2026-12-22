import { useQuery } from '@tanstack/react-query'

import { api } from '../../shared/api/client'

export function StatusPage() {
  const sde = useQuery({ queryKey: ['sde'], queryFn: api.sdeStatus })
  const presets = useQuery({ queryKey: ['presets'], queryFn: api.regionPresets })

  return (
    <div className="status">
      <section className="card">
        <h2>Static data</h2>
        {sde.isPending && <p className="muted">Loading…</p>}
        {sde.isError && <p className="error">Couldn't reach the API. Is the backend running?</p>}
        {sde.data && (
          <>
            <p className={sde.data.imported ? 'ok' : 'notice'}>
              {sde.data.imported
                ? 'Static data is imported.'
                : 'Static data is missing. Import a Fuzzwork SDE dump:'}
            </p>
            {!sde.data.imported && <code>cd backend && go run . eve:sde-import /path/to/sqlite-latest.sqlite</code>}
            <table className="transactions">
              <thead>
                <tr>
                  <th>Table</th>
                  <th>Rows</th>
                </tr>
              </thead>
              <tbody>
                {Object.entries(sde.data.counts).map(([table, rows]) => (
                  <tr key={table}>
                    <td>{table}</td>
                    <td>{rows.toLocaleString('en-US')}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </section>

      <section className="card">
        <h2>Region presets</h2>
        {presets.data?.presets.map((preset) => (
          <div key={preset.name} className="preset">
            <strong>{preset.label}</strong> <span className="muted">({preset.name})</span>
            <div className="muted">{(preset.regions ?? []).join(', ') || '—'}</div>
          </div>
        ))}
      </section>
    </div>
  )
}
