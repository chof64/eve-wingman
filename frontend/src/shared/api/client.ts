import type { RegionPreset, SdeStatus, Snapshot, TradeRoutesResponse, TradeSettings } from './types'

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
  regionPresets: () => request<{ presets: RegionPreset[] }>('/api/eve/region-presets'),
  sdeStatus: () => request<SdeStatus>('/api/eve/sde'),
  storeSnapshots: (body: { preset?: string; regions?: number[] }) =>
    post<{ snapshots: Snapshot[] }>('/api/eve/market-snapshots', body),
  storeTradeRoutes: (body: {
    preset?: string
    regions?: number[]
    settings?: Partial<TradeSettings>
  }) => post<TradeRoutesResponse>('/api/eve/trade-routes', body),
}
