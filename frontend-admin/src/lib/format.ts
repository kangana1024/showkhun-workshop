import type { AlertSeverity, DeviceStatus } from '../api/types'

type Tone = 'neutral' | 'brand' | 'info' | 'success' | 'warning' | 'critical'

export function deviceStatusTone(status: DeviceStatus): Tone {
  switch (status) {
    case 'online':
      return 'success'
    case 'offline':
      return 'neutral'
    case 'error':
      return 'critical'
    case 'maintenance':
      return 'warning'
    default:
      return 'neutral'
  }
}

export function severityTone(severity: AlertSeverity): Tone {
  switch (severity) {
    case 'info':
      return 'info'
    case 'warning':
      return 'warning'
    case 'critical':
      return 'critical'
    default:
      return 'neutral'
  }
}

/** Formats an ISO timestamp as a short locale string, or em dash if absent. */
export function formatDateTime(iso: string | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString()
}

/** Title-cases an enum-ish token like `temperature_humidity`. */
export function humanize(value: string): string {
  return value
    .split('_')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ')
}
