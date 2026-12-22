const units: Array<[number, string]> = [
  [1_000_000_000, 'b'],
  [1_000_000, 'm'],
  [1_000, 'k'],
]

export function isk(value: number): string {
  const abs = Math.abs(value)
  for (const [threshold, suffix] of units) {
    if (abs >= threshold) {
      const scaled = value / threshold
      return `${scaled >= 100 ? Math.round(scaled) : scaled.toFixed(1)}${suffix} ISK`
    }
  }
  return `${Math.round(value).toLocaleString('en-US')} ISK`
}

export function volume(value: number): string {
  if (Math.abs(value) >= 1000) {
    const scaled = value / 1000
    return `${scaled >= 100 ? Math.round(scaled) : scaled.toFixed(1)}k m3`
  }
  return `${value % 1 === 0 ? value : value.toFixed(1)} m3`
}

export function securityClass(security: number): string {
  if (security >= 0.5) return 'sec-high'
  if (security > 0) return 'sec-low'
  return 'sec-null'
}

export function typeIcon(typeId: number): string {
  return `https://images.evetech.net/types/${typeId}/icon?size=64`
}
