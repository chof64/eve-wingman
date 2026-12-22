# eve-wingman

EVE Online trading toolkit, organized as a monorepo: a Laravel Go JSON
API in `backend/` plus a decoupled static SPA (React + Vite + TanStack
Router) in `frontend/` that the backend serves from `backend/public/`.
There is no Inertia frontend; web routes only expose `/api` and the SPA
fallback in `backend/routes/web.go`.

## Project Layout

- `backend/bootstrap/app.go` — Application options: routes, session
  middleware, postgres + sqlite drivers, migrations, commands, services.
- `backend/routes/` — `api.go` (JSON API under `/api`), `web.go` (`/api`
  index and the SPA/JSON fallback).
- `backend/features/` — One vertical package per feature, each owning
  its HTTP handler plus domain code: `trade-routes`, `market-snapshots`
  (package `snapshots`), `sde` (also serves `/region-presets`), `site`.
- `backend/shared/` — Cross-feature code: `esi` (market client).
- `backend/services/` — Shared clients built once (`ESI` from
  `EVE_ESI_BASE`).
- `backend/commands/` — Console commands (`eve:sde-import`, …).
- `backend/database/migrations/` — Forward-only migrations, registered in
  `migrations.All`. Never edit one that has run somewhere shared.
- `frontend/src/features/` — One folder per screen (`trade-finder`,
  `status`); `routes/` holds thin TanStack route shells.
- `frontend/src/shared/` — API client, DTO types, formatting helpers.
- `frontend/` — Standalone Vite SPA; builds into `../backend/public`
  (gitignored). Dev server proxies `/api` and `/up` to the backend on
  port 8000.
- `backend/tests/feature/` — HTTP feature tests using `tests.New(t)`
  (in-memory SQLite via `.env.testing`, ESI faked with `httpclienttest`).
- `backend/features/*/` and `backend/shared/*/` — Pure unit tests live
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
- Keep the engine pure: `backend/features/trade-routes` computes trips
  from slices and settings with no I/O; snapshot storage and ESI refresh
  live in `backend/features/market-snapshots` and take the ESI client as
  a parameter.
- Handlers stay lean and resource-oriented; validate into dedicated input
  structs with `r.Validate`, never into domain structs.
- `eve_market_orders` and SDE tables use EVE's natural keys via the query
  builder (`db.Table`), not ORM models with auto-increment IDs.
- Frontend calls same-origin `/api` only; no hardcoded backend host.
