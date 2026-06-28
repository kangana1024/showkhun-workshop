import { Badge } from '../ui/Badge.js'
import { Card } from '../ui/Card.js'
import { deviceStatusTone } from '../ui/status.js'
import { humanize } from '../ui/format.js'
import type { Device } from '../api/types.js'

import './devices.css'

interface DeviceRowProps {
  device: Device
  onTap: () => void
}

/** DeviceRow is a tappable summary row in the device list. */
export function DeviceRow(props: DeviceRowProps) {
  const { device } = props
  return (
    <Card bindtap={props.onTap}>
      <view className='DeviceRow__head'>
        <view className='DeviceRow__titleBox'>
          <text className='DeviceRow__name'>{device.name}</text>
          <text className='DeviceRow__meta'>
            {humanize(device.type)} · {device.device_id}
          </text>
        </view>
        <Badge label={device.status} tone={deviceStatusTone(device.status)} />
      </view>
    </Card>
  )
}
