import type { Snapshot, TradeRoutesResponse, Trip } from '../../shared/api/types'
import { isk, securityClass, typeIcon, volume } from '../../shared/lib/format'

export function Results({
  response,
  snapshots,
}: {
  response: TradeRoutesResponse | null
  snapshots?: Snapshot[]
}) {
  if (!response) {
    return <p className="muted">Pick a preset, fetch market data, then find routes.</p>
  }

  return (
    <div className="results">
      <SnapshotLine snapshots={response.snapshots} />
      {snapshots && snapshots.length > 0 && (
        <p className="muted">
          Last fetch: {snapshots.map((snapshot) => `${snapshot.region_id} (${snapshot.orders} orders)`).join(', ')}
        </p>
      )}
      {response.trips.length === 0 && <p className="muted">No profitable trips. Widen the preset or loosen the settings.</p>}
      {response.trips.map((trip) => (
        <TripCard key={`${trip.from_station_id}-${trip.to_station_id}`} trip={trip} />
      ))}
    </div>
  )
}

function SnapshotLine({ snapshots }: { snapshots: Snapshot[] }) {
  if (snapshots.length === 0) return null
  return (
    <p className="muted">
      Markets: {snapshots.map((snapshot) => `${snapshot.region_id} (${snapshot.orders} orders)`).join(' · ')}
    </p>
  )
}

function TripCard({ trip }: { trip: Trip }) {
  return (
    <article className="card trip">
      <header className="trip-header">
        <div>
          <strong>
            {trip.from_station} → {trip.to_station}
          </strong>
          <div className="trip-route">
            {trip.security_path.map((system) => (
              <span
                key={`${trip.from_station_id}-${trip.to_station_id}-${system.id}`}
                className={`dot ${securityClass(system.security)}`}
                title={`${system.name} (${system.security.toFixed(1)})`}
              />
            ))}
            <span className="muted">{trip.jumps} jumps</span>
          </div>
        </div>
        <dl className="trip-stats">
          <div>
            <dt>Profit/jump</dt>
            <dd>{isk(trip.profit_per_jump)}</dd>
          </div>
          <div>
            <dt>Profit</dt>
            <dd>{isk(trip.profit)}</dd>
          </div>
          <div>
            <dt>Cost</dt>
            <dd>{isk(trip.cost)}</dd>
          </div>
          <div>
            <dt>Hold</dt>
            <dd>{volume(trip.weight)}</dd>
          </div>
        </dl>
      </header>
      <table className="transactions">
        <thead>
          <tr>
            <th>Item</th>
            <th>Qty</th>
            <th>Buy</th>
            <th>Sell</th>
            <th>Cost</th>
            <th>Profit</th>
          </tr>
        </thead>
        <tbody>
          {trip.transactions.map((tx) => (
            <tr key={`${tx.sell_order.order_id}-${tx.buy_order.order_id}`}>
              <td>
                <span className="item">
                  <img src={typeIcon(tx.sell_order.type_id)} alt="" width={24} height={24} loading="lazy" />
                  {tx.sell_order.type_name}
                </span>
              </td>
              <td>{tx.quantity.toLocaleString('en-US')}</td>
              <td>{isk(tx.sell_order.price)}</td>
              <td>{isk(tx.buy_order.price)}</td>
              <td>{isk(tx.cost)}</td>
              <td>{isk(tx.profit)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </article>
  )
}
