import { useEffect } from '@lynx-js/react'

import { Badge } from '../ui/Badge.js'
import { Button } from '../ui/Button.js'
import { Card } from '../ui/Card.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { severityTone } from '../ui/status.js'
import { humanize } from '../ui/format.js'
import { describeCondition, scopeText } from './alertText.js'
import type { AlertRule } from '../api/types.js'

import './alerts.css'
import './devices.css'

interface AlertDetailProps {
  rule: AlertRule
  read: boolean
  onBack: () => void
  onMarkRead: () => void
  onToggleRead: () => void
}

/** AlertDetail shows one alert rule's full configuration. */
export function AlertDetail(props: AlertDetailProps) {
  const { rule } = props

  // Opening the detail marks the rule as read.
  useEffect(() => {
    props.onMarkRead()
    // Run once on mount for this rule.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <view className='Screen'>
      <view className='Detail__back' bindtap={props.onBack}>
        <text className='Detail__backLabel'>‹ Alerts</text>
      </view>

      <scroll-view className='Alerts__scroll' scroll-orientation='vertical'>
        <view className='Screen__body'>
          <ScreenHeader title={rule.name} subtitle={humanize(rule.type)} />

          <Card>
            {rule.description ? (
              <text className='Detail__description'>{rule.description}</text>
            ) : null}
            <view className='Detail__infoRow'>
              <text className='Detail__infoLabel'>Severity</text>
              <Badge label={rule.severity} tone={severityTone(rule.severity)} />
            </view>
            <view className='Detail__infoRow'>
              <text className='Detail__infoLabel'>Condition</text>
              <text className='Detail__infoValue'>{describeCondition(rule)}</text>
            </view>
            <view className='Detail__infoRow'>
              <text className='Detail__infoLabel'>Scope</text>
              <text className='Detail__infoValue'>{scopeText(rule)}</text>
            </view>
            <view className='Detail__infoRow'>
              <text className='Detail__infoLabel'>Status</text>
              <text className='Detail__infoValue'>
                {rule.enabled ? 'Enabled' : 'Disabled'}
              </text>
            </view>
            {rule.cooldown_seconds ? (
              <view className='Detail__infoRow'>
                <text className='Detail__infoLabel'>Cooldown</text>
                <text className='Detail__infoValue'>{rule.cooldown_seconds}s</text>
              </view>
            ) : null}
          </Card>

          <Card>
            <Button
              label={props.read ? 'Mark as unread' : 'Mark as read'}
              block
              variant='secondary'
              onTap={props.onToggleRead}
            />
          </Card>
        </view>
      </scroll-view>
    </view>
  )
}
