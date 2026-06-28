import type { AlertSeverity, DeviceStatus } from '../api/types.js'
import type { BadgeTone } from './Badge.js'

/** Maps a device status to a badge tone. */
export function deviceStatusTone(status: DeviceStatus): BadgeTone {
  switch (status) {
    case 'online':
      return 'success'
    case 'offline':
      return 'neutral'
    case 'error':
      return 'danger'
    case 'maintenance':
      return 'warning'
    default:
      return 'neutral'
  }
}

/** Maps an alert severity to a badge tone. */
export function severityTone(severity: AlertSeverity): BadgeTone {
  switch (severity) {
    case 'critical':
      return 'danger'
    case 'warning':
      return 'warning'
    case 'info':
      return 'info'
    default:
      return 'neutral'
  }
}
