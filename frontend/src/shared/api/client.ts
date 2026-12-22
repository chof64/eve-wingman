import type { RegionPreset, SdeStatus, Snapshot, TradeRoutesResponse, TradeSettings } from './types'

// Base URL of the backend API. Empty by default (same origin, via the dev
// proxy or a same-domain production setup); set VITE_API_BASE to the backend
// origin when the frontend is deployed on its own domain.
const apiBase: string = import.meta.env.VITE_API_BASE?.replace(/\/$/, '') ?? ''

export class ApiError extends Error {
  status: number
  errors: Record<string, string[]> | null

  constructor(status: number, message: string, errors: Record<string, string[]> | null = null) {
    super(message)
    this.status = status
    this.errors = errors
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { Accept: 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })

  if (!res.ok) {
    let message = `Request failed with status ${res.status}`
    let errors: Record<string, string[]> | null = null
    try {
      const body = (await res.json()) as { message?: string; errors?: Record<string, string[]> }
      if (body.message) message = body.message
      if (body.errors) errors = body.errors
    } catch {
      // Fall through with the default message.
    }
    throw new ApiError(res.status, message, errors)
  }

  return (await res.json()) as T
}

function post<T>(path: string, body: unknown): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

export const api = {
  regionPresets: () => request<{ presets: RegionPreset[] }>(`${apiBase}/eve/region-presets`),
  sdeStatus: () => request<SdeStatus>(`${apiBase}/eve/sde`),
  storeSnapshots: (body: { preset?: string; regions?: number[] }) =>
    post<{ snapshots: Snapshot[] }>(`${apiBase}/eve/market-snapshots`, body),
  storeTradeRoutes: (body: {
    preset?: string
    regions?: number[]
    settings?: Partial<TradeSettings>
  }) => post<TradeRoutesResponse>(`${apiBase}/eve/trade-routes`, body),
}
