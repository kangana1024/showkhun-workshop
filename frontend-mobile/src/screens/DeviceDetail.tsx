import { useState } from '@lynx-js/react'

import { Badge } from '../ui/Badge.js'
import { Button } from '../ui/Button.js'
import { Card } from '../ui/Card.js'
import { Dialog } from '../ui/Dialog.js'
import { ScreenHeader } from '../ui/ScreenHeader.js'
import { StateBlock } from '../ui/StateBlock.js'
import { deviceStatusTone } from '../ui/status.js'
import { humanize, timeAgo } from '../ui/format.js'
import { commandsForType, type CommandPreset } from './commands.js'
import { DeviceCharts } from './DeviceCharts.js'
import { useDeviceDetail } from './useDeviceDetail.js'

import './devices.css'

interface DeviceDetailProps {
  deviceId: string
  onBack: () => void
}

/** DeviceDetail shows one device and lets the user issue control commands. */
export function DeviceDetail(props: DeviceDetailProps) {
  const { loading, error, device, sending, feedback, reload, sendCommand } =
    useDeviceDetail(props.deviceId)
  const [pending, setPending] = useState<CommandPreset | null>(null)
  const [showCharts, setShowCharts] = useState(false)

  if (showCharts && device) {
    return (
      <DeviceCharts
        deviceId={device.device_id}
        deviceType={device.type}
        deviceName={device.name}
        onBack={() => setShowCharts(false)}
      />
    )
  }

  const confirmCommand = async () => {
    if (!pending) return
    await sendCommand(pending.command)
    setPending(null)
  }

  return (
    <view className='Screen'>
      <view className='Detail__back' bindtap={props.onBack}>
        <text className='Detail__backLabel'>‹ Devices</text>
      </view>

      {loading ? (
        <StateBlock title='Loading device…' />
      ) : error || !device ? (
        <StateBlock
          title='Could not load device'
          text={error ?? 'device not found'}
          action={{ label: 'Try again', onTap: reload }}
        />
      ) : (
        <scroll-view className='Devices__scroll' scroll-orientation='vertical'>
          <view className='Screen__body'>
            <ScreenHeader title={device.name} subtitle={device.device_id} />

            <Card>
              <view className='Detail__infoRow'>
                <text className='Detail__infoLabel'>Status</text>
                <Badge label={device.status} tone={deviceStatusTone(device.status)} />
              </view>
              <view className='Detail__infoRow'>
                <text className='Detail__infoLabel'>Type</text>
                <text className='Detail__infoValue'>{humanize(device.type)}</text>
              </view>
              <view className='Detail__infoRow'>
                <text className='Detail__infoLabel'>Enabled</text>
                <text className='Detail__infoValue'>{device.enabled ? 'Yes' : 'No'}</text>
              </view>
              <view className='Detail__infoRow'>
                <text className='Detail__infoLabel'>Last seen</text>
                <text className='Detail__infoValue'>{timeAgo(device.last_seen_at)}</text>
              </view>
              {device.description ? (
                <view className='Detail__infoRow'>
                  <text className='Detail__infoLabel'>Description</text>
                  <text className='Detail__infoValue'>{device.description}</text>
                </view>
              ) : null}
            </Card>

            <Card>
              <Button
                label='View readings'
                block
                variant='primary'
                onTap={() => setShowCharts(true)}
              />
            </Card>

            <Card>
              <text className='Detail__sectionTitle'>Commands</text>
              <view className='Detail__commandList'>
                {commandsForType(device.type).map((preset) => (
                  <view key={preset.command.action} className='Detail__commandButton'>
                    <Button
                      label={preset.label}
                      block
                      variant={preset.destructive ? 'danger' : 'secondary'}
                      disabled={sending}
                      onTap={() => setPending(preset)}
                    />
                  </view>
                ))}
              </view>
              {feedback ? <text className='Detail__feedback'>{feedback}</text> : null}
            </Card>
          </view>
        </scroll-view>
      )}

      <Dialog
        visible={pending !== null}
        title={pending ? `${pending.label}?` : ''}
        message={
          pending && device
            ? `Send "${pending.command.action}" to ${device.name}?`
            : undefined
        }
        confirmLabel={pending?.label}
        destructive={pending?.destructive}
        busy={sending}
        onConfirm={confirmCommand}
        onCancel={() => setPending(null)}
      />
    </view>
  )
}
