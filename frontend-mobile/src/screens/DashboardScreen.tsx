import { ScreenHeader } from '../ui/ScreenHeader.js'
import { Card } from '../ui/Card.js'

/**
 * DashboardScreen will host the real-time sensor dashboard. The live data
 * wiring (WebSocket + sensor cards) is added in a later step; this is the
 * navigable shell.
 */
export function DashboardScreen() {
  return (
    <view className='Screen'>
      <ScreenHeader title='Dashboard' subtitle='Live sensor overview' />
      <view className='Screen__body'>
        <Card>
          <text className='Placeholder__text'>
            Real-time sensor data will appear here.
          </text>
        </Card>
      </view>
    </view>
  )
}
