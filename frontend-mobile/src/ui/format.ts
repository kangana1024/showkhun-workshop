/** Formats a numeric sensor value to a sensible fixed precision. */
export function formatValue(value: number): string {
  if (!Number.isFinite(value)) return '—'
  if (Number.isInteger(value)) return String(value)
  return value.toFixed(2)
}

/** Renders an ISO timestamp as a short relative "time ago" string. */
export function timeAgo(iso?: string): string {
  if (!iso) return 'no data yet'
  const then = Date.parse(iso)
  if (Number.isNaN(then)) return 'no data yet'
  const seconds = Math.max(0, Math.floor((Date.now() - then) / 1000))
  if (seconds < 5) return 'just now'
  if (seconds < 60) return `${seconds}s ago`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

/** Humanizes a snake_case field/type name, e.g. `temperature_humidity`. */
export function humanize(key: string): string {
  return key
    .split(/[_\s]+/)
    .filter(Boolean)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ')
}
