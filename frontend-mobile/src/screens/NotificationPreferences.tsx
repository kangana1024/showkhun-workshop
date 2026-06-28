import { Card } from '../ui/Card.js'
import { Toggle } from '../ui/Toggle.js'
import { useNotificationPrefs } from './notificationPrefs.js'
import type { AlertSeverity } from '../api/types.js'

import './alerts.css'

const SEVERITIES: { value: AlertSeverity; label: string; hint: string }[] = [
  { value: 'critical', label: 'Critical', hint: 'Urgent issues needing action' },
  { value: 'warning', label: 'Warning', hint: 'Conditions worth watching' },
  { value: 'info', label: 'Info', hint: 'Low-priority notices' },
]

/**
 * NotificationPreferences is an in-app settings panel. These preferences govern
 * in-app behaviour only; backend alert delivery is via an operator-configured
 * webhook, so there is no server-side per-user routing to update here.
 */
export function NotificationPreferences() {
  const { prefs, setEnabled, setSeverity } = useNotificationPrefs()

  return (
    <view className='Screen__body'>
      <Card>
        <view className='Prefs__row'>
          <view className='Prefs__rowText'>
            <text className='Prefs__rowLabel'>Notifications</text>
            <text className='Prefs__rowHint'>Show alert notifications in the app</text>
          </view>
          <Toggle value={prefs.enabled} onChange={setEnabled} />
        </view>
      </Card>

      <Card>
        {SEVERITIES.map((s) => (
          <view key={s.value} className='Prefs__row'>
            <view className='Prefs__rowText'>
              <text className='Prefs__rowLabel'>{s.label}</text>
              <text className='Prefs__rowHint'>{s.hint}</text>
            </view>
            <Toggle
              value={prefs.bySeverity[s.value]}
              disabled={!prefs.enabled}
              onChange={(v) => setSeverity(s.value, v)}
            />
          </view>
        ))}
      </Card>
    </view>
  )
}
