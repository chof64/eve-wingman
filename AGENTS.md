# eve-wingman

EVE Online trading toolkit, organized as a monorepo: a Laravel Go JSON
API in `backend/` plus a decoupled static SPA (React + Vite + TanStack
Router) in `frontend/`. Each deploys on its own and owns its own `/up`
health check. The backend is API-only: no web routes, no sessions, no
server-rendered frontend.

## Project Layout

- `backend/app/` — Application assembly: `Options()` (API routes at
  `/`, CORS, drivers, migrations) plus the console command registry;
  commands live with their features.
- `backend/routes/` — `api.go` wires the JSON API served at `/*`, plus
  one vertical package per feature, each owning its routes, HTTP
  handler, and domain code: `trade-routes`, `market-snapshots`
  (package `snapshots`), `sde` (also serves `/region-presets` and owns
  the `eve:sde-import` command).
- `backend/shared/` — Cross-feature code: `esi` (market client).
- `backend/services/` — Shared clients built once (`ESI` from
  `EVE_ESI_BASE`). Stays separate from `app/`: feature handlers import
  it, so merging it there would be an import cycle.
- `backend/database/migrations/` — Forward-only migrations, registered in
  `migrations.All`. Never edit one that has run somewhere shared.
- `frontend/src/features/` — One folder per screen (`trade-finder`,
  `status`); `routes/` holds thin TanStack route shells.
- `frontend/src/shared/` — API client, DTO types, formatting helpers.
- `frontend/` — Standalone Vite SPA; builds to `dist/`, serves its own
  `/up` from `public/up`. Dev server proxies `/eve` and `/version` to
  the backend on port 8000. API base overridable via `VITE_API_BASE`
  (see `.env.example`).
- `backend/tests/feature/` — HTTP feature tests using `tests.New(t)`
  (in-memory SQLite via `.env.testing`, ESI faked with `httpclienttest`).
- `backend/routes/*/` and `backend/shared/*/` — Pure unit tests live
  beside the code (`engine_test.go`, …).

## Commands

- Backend (in `backend/`): `go test ./...`, `go vet ./...`,
  `gofmt -w <files>`
- App commands (in `backend/`): `go run . <command>` (`serve`, `migrate`,
  `eve:sde-import`, `route:list`) — the `laravel` CLI is not installed here.
- Frontend (in `frontend/`): `npm run dev`, `npm run build`,
  `npm run types:check`
- Postgres (in `backend/`): `docker compose up -d postgres` (dev DB
  `evewingman`)

## Conventions

- Check the installed framework docs first. Never guess Laravel Go APIs
  from Laravel PHP or other Go frameworks — use the
  `writing-laravel-go-apps` skill to locate and read the exact Markdown
  docs for the installed `go.laravel.com` version.
- Keep the engine pure: `backend/routes/trade-routes` computes trips
  from slices and settings with no I/O; snapshot storage and ESI refresh
  live in `backend/routes/market-snapshots` and take the ESI client as
  a parameter.
- Handlers stay lean and resource-oriented; validate into dedicated input
  structs with `r.Validate`, never into domain structs.
- `eve_market_orders` and SDE tables use EVE's natural keys via the query
  builder (`db.Table`), not ORM models with auto-increment IDs.
- Frontend calls the API via relative paths by default; the base is
  configurable via `VITE_API_BASE`, never hardcoded.
