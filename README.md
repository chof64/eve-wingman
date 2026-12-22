# eve-wingman

A toolkit for EVE Online traders. It starts as a cleanroom port of
[EveMarketProphet](https://github.com/georgwacker/EveMarketProphet) —
opportunistic haulage between market hubs — on a modern stack, with room to
grow into appraisals (in the spirit of
[go-evepraisal](https://github.com/evepraisal/go-evepraisal)) and more.

## Stack

- **Backend:** [Laravel Go](https://laravel.com/go) JSON API on Go 1.27
- **Database:** PostgreSQL 17 (SQLite in-memory for tests)
- **Frontend:** static client-side SPA — React 19 + Vite + TanStack Router,
  served by the backend from `backend/public/` in production

## Prerequisites

- Go 1.27+
- Node.js 22+ and npm
- Docker (for PostgreSQL)

## Quickstart

```sh
cd backend
cp .env.example .env
go run . key:generate

docker compose up -d postgres
go run . migrate

# Static data from the Fuzzwork SDE dump
# (~1 GB download, see https://www.fuzzwork.co.uk/dump/)
go run . eve:sde-import /path/to/sqlite-latest.sqlite

# Backend API on http://localhost:8000
go run . serve

# Frontend dev server on http://localhost:5173 (proxies /api to the backend)
cd ../frontend && npm install && npm run dev
```

For a production-feeling setup, build the SPA into `backend/public/` and
use the backend alone:

```sh
cd frontend && npm run build
cd ../backend && go run . serve
```

## How it works

1. **Fetch Data** pulls live market orders from ESI per region and snapshots
   them into `eve_market_orders` (10-minute freshness TTL).
2. **Find Routes** pairs cheap sell orders with expensive buy orders, packs
   them into capital- and cargo-limited trips, routes them through the
   stargate graph, and ranks trips by profit per jump.

Region presets (`hubs-main`, `hubs-all`, `all`) live in `backend/features/sde/presets.go`.

## API

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api` | API index |
| GET | `/api/version` | Framework version |
| GET | `/api/eve/region-presets` | Region presets with resolved IDs |
| GET | `/api/eve/sde` | Static-data import status and counts |
| POST | `/api/eve/market-snapshots` | Fetch ESI orders (`{preset}` or `{regions}`) |
| POST | `/api/eve/trade-routes` | Ranked trips (`{preset\|regions, settings?}`) |

`GET /up` is the health check. Unknown non-API paths serve the SPA's
`index.html` when the frontend has been built.

## Layout

Monorepo: the Go API lives in `backend/`, the SPA in `frontend/`.

- `backend/features/` — one vertical package per feature, each owning
  its HTTP handler plus domain code: `trade-routes/` (pure route
  engine, stargate graph), `market-snapshots/` (order store,
  freshness, ESI refresh), `sde/` (static data, presets, dump
  import, region resolution), `site/` (API index, SPA fallback)
- `backend/shared/esi/` — ESI market client (paged, concurrent,
  retried) used by all features
- `backend/routes/` — `api.go` (JSON API) and `web.go` (SPA fallback)
  wire feature handlers to URLs
- `backend/commands/` — console commands (`eve:sde-import`, …)
- `backend/database/migrations/` — forward-only migrations
- `frontend/src/features/` — one folder per screen (`trade-finder`,
  `status`); `routes/` holds thin TanStack route shells
- `frontend/src/shared/` — API client, DTO types, formatting helpers

## Testing

```sh
cd backend && go test ./...   # backend (in-memory SQLite, ESI faked)
cd frontend
npm run types:check            # frontend typecheck
npm run build                  # frontend production build
```

## Port notes

The engine reimplements EveMarketProphet's behavior from scratch in
idiomatic Go — no original code was copied. Faithful details include the
2%-minus-Accounting tax curve, the buy-order minimum-volume commit rule,
highsec-only routing, and the classic default settings. Known deltas from
the original:

- Orders at player structures are skipped (the SDE knows NPC stations
  only); structure support via ESI universe endpoints is future work.
- Player location, waypoints, and market-window actions need EVE SSO,
  which isn't wired yet — set the location system ID in settings for now.
- Snapshots refresh synchronously inside API calls; background refresh
  jobs are future work.
