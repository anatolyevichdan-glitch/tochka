// Временная передача секретного номера обращения между страницами.
export function normalizeTracking(value: string): string | null {
  const normalized=value.trim().toUpperCase()
  return /^OTK-[A-F0-9]{64}$/.test(normalized) ? normalized : null
}

let pendingTracking: string | null=null
export function handoffTracking(value: string): void { pendingTracking=normalizeTracking(value) }
export function takeTracking(): string { const value=pendingTracking;pendingTracking=null;return value??'' }
