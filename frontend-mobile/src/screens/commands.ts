import type { CommandPayload } from '../api/client.js'
import type { DeviceType } from '../api/types.js'

export interface CommandPreset {
  label: string
  /** action must satisfy the backend validator: alphanumeric plus dashes. */
  command: CommandPayload
  destructive?: boolean
}

const COMMON: CommandPreset[] = [
  { label: 'Reboot', command: { action: 'reboot' }, destructive: true },
  { label: 'Refresh status', command: { action: 'refresh-status' } },
]

const BY_TYPE: Record<DeviceType, CommandPreset[]> = {
  relay: [
    { label: 'Turn on', command: { action: 'turn-on' } },
    { label: 'Turn off', command: { action: 'turn-off' }, destructive: true },
  ],
  temperature_humidity: [
    { label: 'Calibrate', command: { action: 'calibrate' } },
  ],
  motion: [
    { label: 'Arm', command: { action: 'arm' } },
    { label: 'Disarm', command: { action: 'disarm' }, destructive: true },
  ],
  gateway: [
    { label: 'Sync devices', command: { action: 'sync' } },
  ],
}

/** Returns the available command presets for a device type. */
export function commandsForType(type: DeviceType): CommandPreset[] {
  return [...(BY_TYPE[type] ?? []), ...COMMON]
}
