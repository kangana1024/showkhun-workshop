import { useMemo, useState } from '@lynx-js/react'

import { Card } from '../ui/Card.js'
import { FilterChips, type ChipOption } from '../ui/FilterChips.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { StateBlock } from '../ui/StateBlock.js'
import { formatValue, humanize } from '../ui/format.js'
import type { ReadingsParams } from '../api/client.js'
import { LineChart } from './LineChart.js'
import { seriesStats } from './chart.js'
import { useReadings } from './useReadings.js'

import './charts.css'

interface RangeOption {
  value: string
  label: string
  // A sensible downsample window per range keeps the series readable.
  window: string
}

const RANGES: RangeOption[] = [
  { value: '1h', label: '1H', window: '1m' },
  { value: '6h', label: '6H', window: '5m' },
  { value: '24h', label: '24H', window: '15m' },
  { value: '168h', label: '7D', window: '1h' },
]

const FALLBACK_FIELDS_BY_TYPE: Record<string, string[]> = {
  temperature_humidity: ['temperature', 'humidity'],
  motion: ['motion'],
  relay: ['state'],
  gateway: ['rssi'],
}

interface DeviceChartsProps {
  deviceId: string
  deviceType: string
  deviceName: string
  onBack: () => void
}

/** DeviceCharts visualizes a device's readings with range/field/window control. */
export function DeviceCharts(props: DeviceChartsProps) {
  const fieldChoices = FALLBACK_FIELDS_BY_TYPE[props.deviceType] ?? ['temperature']
  const [field, setField] = useState<string>(fieldChoices[0])
  const [rangeValue, setRangeValue] = useState<string>('6h')

  const range = RANGES.find((r) => r.value === rangeValue) ?? RANGES[1]

  const params = useMemo<ReadingsParams>(
    () => ({
      range: range.value,
      field,
      window: range.window,
      aggregate: 'mean',
      limit: 500,
    }),
    [range.value, range.window, field],
  )

  const { loading, error, points, meta, reload } = useReadings(props.deviceId, params)
  const stats = seriesStats(points)

  const rangeOptions: ChipOption<string>[] = RANGES.map((r) => ({
    value: r.value,
    label: r.label,
  }))
  const fieldOptions: ChipOption<string>[] = fieldChoices.map((f) => ({
    value: f,
    label: humanize(f),
  }))

  return (
    <view className='Screen'>
      <view className='Detail__back' bindtap={props.onBack}>
        <text className='Detail__backLabel'>‹ Back</text>
      </view>

      <scroll-view className='Charts__scroll' scroll-orientation='vertical'>
        <view className='Screen__body'>
          <ScreenHeader
            title='Readings'
            subtitle={props.deviceName}
            action={{ label: 'Refresh', onTap: reload }}
          />

          <Card>
            <text className='Charts__controlLabel'>Metric</text>
            <FilterChips options={fieldOptions} active={field} onSelect={setField} />
            <text className='Charts__controlLabel'>Range</text>
            <FilterChips
              options={rangeOptions}
              active={rangeValue}
              onSelect={setRangeValue}
            />
          </Card>

          <Card>
            {loading ? (
              <StateBlock title='Loading readings…' />
            ) : error ? (
              <StateBlock
                title='Could not load readings'
                text={error}
                action={{ label: 'Try again', onTap: reload }}
              />
            ) : points.length === 0 ? (
              <StateBlock
                title='No data in range'
                text='Try a wider time range or a different metric.'
              />
            ) : (
              <view>
                <LineChart points={points} />
                {stats ? (
                  <view className='Charts__stats'>
                    <view className='Charts__stat'>
                      <text className='Charts__statValue'>{formatValue(stats.last)}</text>
                      <text className='Charts__statLabel'>Latest</text>
                    </view>
                    <view className='Charts__stat'>
                      <text className='Charts__statValue'>{formatValue(stats.min)}</text>
                      <text className='Charts__statLabel'>Min</text>
                    </view>
                    <view className='Charts__stat'>
                      <text className='Charts__statValue'>{formatValue(stats.max)}</text>
                      <text className='Charts__statLabel'>Max</text>
                    </view>
                    <view className='Charts__stat'>
                      <text className='Charts__statValue'>{stats.count}</text>
                      <text className='Charts__statLabel'>Points</text>
                    </view>
                  </view>
                ) : null}
                {meta ? (
                  <text className='Charts__metaLine'>
                    {humanize(field)} · {meta.range}
                    {meta.window ? ` · ${meta.aggregate ?? 'mean'} per ${meta.window}` : ''}
                  </text>
                ) : null}
              </view>
            )}
          </Card>
        </view>
      </scroll-view>
    </view>
  )
}
