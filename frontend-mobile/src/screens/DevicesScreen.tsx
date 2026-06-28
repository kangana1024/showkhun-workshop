import { ScreenHeader } from '../ui/ScreenHeader.js'
import { Card } from '../ui/Card.js'

/**
 * DevicesScreen will list devices and host device control. The list/detail and
 * command flows are added in a later step; this is the navigable shell.
 */
export function DevicesScreen() {
  return (
    <view className='Screen'>
      <ScreenHeader title='Devices' subtitle='Manage and control devices' />
      <view className='Screen__body'>
        <Card>
          <text className='Placeholder__text'>
            Your devices will be listed here.
          </text>
        </Card>
      </view>
    </view>
  )
}
