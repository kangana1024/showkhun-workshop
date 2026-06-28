import { lazy, Suspense, useMemo, useState } from 'react'
import { PageHeader } from '../components/layout/PageHeader'
import { Card, CardHeader } from '../components/ui/Card'
import { LoadingState, ErrorState, StateBlock } from '../components/ui/StateBlock'
import { ApiError } from '../api/client'
import type { Device, LiveReading } from '../api/types'
import { deviceRoom } from '../api/realtime'
import { useDevicesQuery } from '../features/devices/queries'
import { OverviewStats } from '../features/monitoring/OverviewStats'
import { AlertRulesOverview } from '../features/monitoring/AlertRulesOverview'
import {
  DeviceStatusGrid,
  type LiveSnapshot,
} from '../features/monitoring/DeviceStatusGrid'
import { ConnectionBadge } from '../features/monitoring/ConnectionBadge'
import { RangeControl } from '../features/monitoring/RangeControl'
import {
  RANGE_OPTIONS,
  type RangeOption,
} from '../features/monitoring/rangeOptions'
import { useRealtime } from '../features/monitoring/useRealtime'
import { useReadingsQuery } from '../features/monitoring/queries'
import { useNow } from '../lib/useNow'

// recharts is a sizeable dependency, so the chart is split into its own chunk
// and only loaded when the monitoring page renders it.
const ReadingsChart = lazy(() =>
  import('../features/monitoring/ReadingsChart').then((m) => ({
    default: m.ReadingsChart,
  })),
)

export function MonitoringPage() {
  const devicesQ = useDevicesQuery({ limit: 100, sort: 'name' })
  const devices = useMemo(() => devicesQ.data?.devices ?? [], [devicesQ.data])

  // The user's explicit pick (if any); the effective selection falls back to the
  // first device, computed during render to avoid a setState-in-effect.
  const [pickedId, setPickedId] = useState<string | undefined>(undefined)
  const [range, setRange] = useState<RangeOption>(RANGE_OPTIONS[1])

  // Live readings keyed by device_id, updated from WS messages.
  const [live, setLive] = useState<Record<string, LiveSnapshot>>({})
  // Ticking clock so "live" badges decay even without new messages.
  const now = useNow(1_000)

  const selectedId =
    pickedId && devices.some((d) => d.device_id === pickedId)
      ? pickedId
      : devices[0]?.device_id

  // Subscribe to every visible device's room so the grid lights up live.
  const rooms = useMemo(
    () => devices.map((d) => deviceRoom(d.device_id)),
    [devices],
  )

  const connection = useRealtime({
    rooms,
    enabled: devices.length > 0,
    onReading: (reading: LiveReading) => {
      setLive((prev) => ({
        ...prev,
        [reading.device_id]: { reading, receivedAt: Date.now() },
      }))
    },
  })

  const selectedDevice = devices.find((d) => d.device_id === selectedId)

  const readingsQ = useReadingsQuery(
    selectedId,
    useMemo(
      () => ({
        range: range.range,
        window: range.window,
        aggregate: range.aggregate,
        limit: 1000,
        source: range.window ? ('downsampled' as const) : undefined,
      }),
      [range],
    ),
  )

  function onSelect(device: Device) {
    setPickedId(device.device_id)
  }

  return (
    <>
      <PageHeader
        title="Monitoring"
        description="Live device status and sensor readings."
        actions={<ConnectionBadge state={connection} />}
      />

      <div className="mb-6">
        <OverviewStats />
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <Card>
            <CardHeader
              title="Device status"
              subtitle="Select a device to chart its readings. Cards light up as live data arrives."
            />
            {devicesQ.isLoading ? (
              <LoadingState />
            ) : devicesQ.error ? (
              <ErrorState
                message={
                  devicesQ.error instanceof ApiError
                    ? devicesQ.error.message
                    : 'Failed to load devices'
                }
                onRetry={() => void devicesQ.refetch()}
              />
            ) : devices.length === 0 ? (
              <StateBlock
                title="No devices"
                description="Register a device to start monitoring."
              />
            ) : (
              <DeviceStatusGrid
                devices={devices}
                live={live}
                now={now}
                selectedId={selectedId}
                onSelect={onSelect}
              />
            )}
          </Card>
        </div>

        <AlertRulesOverview />
      </div>

      <div className="mt-6">
        <Card>
          <CardHeader
            title={
              selectedDevice
                ? `Readings — ${selectedDevice.name}`
                : 'Readings'
            }
            subtitle={selectedDevice?.device_id}
            action={<RangeControl value={range} onChange={setRange} />}
          />
          {!selectedId ? (
            <StateBlock
              title="No device selected"
              description="Pick a device above to see its readings."
            />
          ) : readingsQ.isLoading ? (
            <LoadingState />
          ) : readingsQ.error ? (
            <ErrorState
              message={
                readingsQ.error instanceof ApiError
                  ? readingsQ.error.message
                  : 'Failed to load readings'
              }
              onRetry={() => void readingsQ.refetch()}
            />
          ) : (
            <Suspense fallback={<LoadingState />}>
              <ReadingsChart rows={readingsQ.data?.data ?? []} />
            </Suspense>
          )}
        </Card>
      </div>
    </>
  )
}
