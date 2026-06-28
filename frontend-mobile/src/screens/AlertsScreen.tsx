import { ScreenHeader } from '../ui/ScreenHeader.js'
import { Card } from '../ui/Card.js'

/**
 * AlertsScreen will surface alert rules and triggered alerts. The alerting UI
 * is added in a later step; this is the navigable shell.
 */
export function AlertsScreen() {
  return (
    <view className='Screen'>
      <ScreenHeader title='Alerts' subtitle='Monitoring and notifications' />
      <view className='Screen__body'>
        <Card>
          <text className='Placeholder__text'>
            Alert rules and activity will appear here.
          </text>
        </Card>
      </view>
    </view>
  )
}
