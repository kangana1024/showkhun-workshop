import { Badge } from '../ui/Badge.js'
import { Card } from '../ui/Card.js'
import { deviceStatusTone } from '../ui/status.js'
import { formatValue, humanize, timeAgo } from '../ui/format.js'
import type { DeviceLive } from './useDashboard.js'

import './dashboard.css'

interface SensorCardProps {
  item: DeviceLive
  onTap?: () => void
}

/** SensorCard shows one device with its latest live field readings. */
export function SensorCard(props: SensorCardProps) {
  const { device, fields, updatedAt } = props.item
  const entries = fields ? Object.entries(fields) : []

  return (
    <Card bindtap={props.onTap}>
      <view className='SensorCard__head'>
        <view className='SensorCard__titleBox'>
          <text className='SensorCard__name'>{device.name}</text>
          <text className='SensorCard__id'>{device.device_id}</text>
        </view>
        <Badge label={device.status} tone={deviceStatusTone(device.status)} />
      </view>

      {entries.length > 0 ? (
        <view className='SensorCard__metrics'>
          {entries.map(([field, value]) => (
            <view key={field} className='SensorCard__metric'>
              <text className='SensorCard__metricValue'>{formatValue(value)}</text>
              <text className='SensorCard__metricLabel'>{humanize(field)}</text>
            </view>
          ))}
        </view>
      ) : (
        <text className='SensorCard__waiting'>Waiting for live data…</text>
      )}

      <text className='SensorCard__updated'>{timeAgo(updatedAt)}</text>
    </Card>
  )
}
