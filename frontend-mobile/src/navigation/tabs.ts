export type TabKey = 'dashboard' | 'devices' | 'alerts' | 'settings'

export interface TabDef {
  key: TabKey
  label: string
  icon: string
}

export const TABS: TabDef[] = [
  { key: 'dashboard', label: 'Dashboard', icon: '📊' },
  { key: 'devices', label: 'Devices', icon: '🔌' },
  { key: 'alerts', label: 'Alerts', icon: '🔔' },
  { key: 'settings', label: 'Settings', icon: '⚙️' },
]
