import { Badge } from '../ui/Badge.js'
import { Card } from '../ui/Card.js'
import { severityTone } from '../ui/status.js'
import { describeCondition, scopeText } from './alertText.js'
import type { AlertRule } from '../api/types.js'

import './alerts.css'

interface AlertRowProps {
  rule: AlertRule
  read: boolean
  onTap: () => void
}

/** AlertRow is a tappable alert-rule summary with severity and read state. */
export function AlertRow(props: AlertRowProps) {
  const { rule } = props
  return (
    <Card bindtap={props.onTap}>
      <view className='AlertRow__head'>
        <view className='AlertRow__titleBox'>
          {!props.read ? <view className='AlertRow__unreadDot' /> : null}
          <text
            className={props.read ? 'AlertRow__name AlertRow__name--read' : 'AlertRow__name'}
          >
            {rule.name}
          </text>
        </view>
        <Badge label={rule.severity} tone={severityTone(rule.severity)} />
      </view>
      <text className='AlertRow__condition'>{describeCondition(rule)}</text>
      <text className='AlertRow__scope'>
        {scopeText(rule)} · {rule.enabled ? 'Enabled' : 'Disabled'}
      </text>
    </Card>
  )
}
