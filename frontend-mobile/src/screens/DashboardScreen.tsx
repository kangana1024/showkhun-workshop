import { ScreenHeader } from '../ui/ScreenHeader.js'
import { StateBlock } from '../ui/StateBlock.js'
import { SensorCard } from './SensorCard.js'
import { useDashboard } from './useDashboard.js'
import type { ConnectionState } from '../api/realtime.js'

import './dashboard.css'

function connectionLabel(state: ConnectionState): string {
  switch (state) {
    case 'open':
      return 'Live'
    case 'connecting':
      return 'Connecting…'
    case 'reconnecting':
      return 'Reconnecting…'
    case 'closed':
      return 'Disconnected'
    default:
      return ''
  }
}

/** DashboardScreen shows a live, auto-updating overview of every device. */
export function DashboardScreen() {
  const { loading, refreshing, error, connection, items, refresh } = useDashboard()

  const onScrollToUpper = () => {
    // Pull-to-refresh: reaching the top edge re-fetches the device list.
    if (!refreshing && !loading) refresh()
  }

  return (
    <view className='Screen'>
      <ScreenHeader
        title='Dashboard'
        subtitle='Live sensor overview'
        action={{ label: 'Refresh', onTap: refresh }}
      />

      <view className='Dashboard__status'>
        <view className={`Dashboard__statusDot Dashboard__statusDot--${connection}`} />
        <text className='Dashboard__statusText'>{connectionLabel(connection)}</text>
      </view>

      {loading ? (
        <StateBlock title='Loading devices…' />
      ) : error ? (
        <StateBlock
          title='Could not load devices'
          text={error}
          action={{ label: 'Try again', onTap: refresh }}
        />
      ) : items.length === 0 ? (
        <StateBlock
          title='No devices yet'
          text='Register a device to see live readings here.'
          action={{ label: 'Refresh', onTap: refresh }}
        />
      ) : (
        <scroll-view
          className='Dashboard__scroll'
          scroll-orientation='vertical'
          upper-threshold={4}
          bindscrolltoupper={onScrollToUpper}
        >
          <view className='Screen__body'>
            {refreshing ? (
              <text className='Dashboard__refreshHint'>Refreshing…</text>
            ) : (
              <text className='Dashboard__refreshHint'>Pull down to refresh</text>
            )}
            {items.map((item) => (
              <SensorCard key={item.device.id} item={item} />
            ))}
          </view>
        </scroll-view>
      )}
    </view>
  )
}
