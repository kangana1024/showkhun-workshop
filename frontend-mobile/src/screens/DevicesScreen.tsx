import { useState } from '@lynx-js/react'

import { FilterChips, type ChipOption } from '../ui/FilterChips.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { SearchInput } from '../ui/SearchInput.js'
import { StateBlock } from '../ui/StateBlock.js'
import { DeviceDetail } from './DeviceDetail.js'
import { DeviceRow } from './DeviceRow.js'
import { useDevices, type StatusFilter } from './useDevices.js'

import './devices.css'

const STATUS_OPTIONS: ChipOption<StatusFilter>[] = [
  { value: 'all', label: 'All' },
  { value: 'online', label: 'Online' },
  { value: 'offline', label: 'Offline' },
  { value: 'error', label: 'Error' },
  { value: 'maintenance', label: 'Maintenance' },
]

/** DevicesScreen lists devices with search/filter and drills into detail. */
export function DevicesScreen() {
  const state = useDevices()
  const [selectedId, setSelectedId] = useState<string | null>(null)

  if (selectedId) {
    return (
      <DeviceDetail deviceId={selectedId} onBack={() => setSelectedId(null)} />
    )
  }

  return (
    <view className='Screen'>
      <ScreenHeader
        title='Devices'
        subtitle='Manage and control devices'
        action={{ label: 'Refresh', onTap: state.refresh }}
      />
      <view className='Screen__body'>
        <SearchInput
          placeholder='Search by name or id'
          onChange={state.setSearch}
        />
        <FilterChips
          options={STATUS_OPTIONS}
          active={state.status}
          onSelect={state.setStatus}
        />
      </view>

      {state.loading ? (
        <StateBlock title='Loading devices…' />
      ) : state.error ? (
        <StateBlock
          title='Could not load devices'
          text={state.error}
          action={{ label: 'Try again', onTap: state.refresh }}
        />
      ) : state.devices.length === 0 ? (
        <StateBlock
          title='No matching devices'
          text='Adjust your search or filters.'
        />
      ) : (
        <scroll-view className='Devices__scroll' scroll-orientation='vertical'>
          <view className='Screen__body'>
            {state.devices.map((device) => (
              <DeviceRow
                key={device.id}
                device={device}
                onTap={() => setSelectedId(device.device_id)}
              />
            ))}
          </view>
        </scroll-view>
      )}
    </view>
  )
}
