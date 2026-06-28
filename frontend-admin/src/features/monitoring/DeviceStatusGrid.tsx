import { Radio } from 'lucide-react'
import type { Device, LiveReading } from '../../api/types'
import { Badge } from '../../components/ui/Badge'
import { deviceStatusTone, humanize } from '../../lib/format'

export interface LiveSnapshot {
  reading: LiveReading
  receivedAt: number
}

interface DeviceStatusGridProps {
  devices: Device[]
  /** Latest live reading per device_id, keyed for O(1) lookup. */
  live: Record<string, LiveSnapshot>
  /** Current time (epoch ms) supplied by the parent's ticking clock so the
   * "live" indicator decays without reading impure Date.now() during render. */
  now: number
  selectedId?: string
  onSelect?: (device: Device) => void
}

/** Window after a reading during which a device is shown as "live". */
const LIVE_WINDOW_MS = 10_000

/** Compact summary of the first few numeric fields in a live reading. */
function summarise(reading: LiveReading): string {
  const entries = Object.entries(reading.fields).slice(0, 3)
  if (entries.length === 0) return 'no fields'
  return entries.map(([k, v]) => `${k} ${v}`).join(' · ')
}

export function DeviceStatusGrid({
  devices,
  live,
  now,
  selectedId,
  onSelect,
}: DeviceStatusGridProps) {
  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
      {devices.map((d) => {
        const snapshot = live[d.device_id]
        const isLive =
          snapshot && now - snapshot.receivedAt < LIVE_WINDOW_MS
        const selected = d.device_id === selectedId
        return (
          <button
            key={d.id}
            type="button"
            onClick={() => onSelect?.(d)}
            className={[
              'rounded-lg border bg-surface p-4 text-left transition-colors',
              selected
                ? 'border-brand'
                : 'border-border hover:border-brand/50',
            ].join(' ')}
          >
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <p className="truncate text-sm font-medium text-foreground">
                  {d.name}
                </p>
                <p className="truncate font-mono text-xs text-muted">
                  {d.device_id}
                </p>
              </div>
              <Badge tone={deviceStatusTone(d.status)}>{d.status}</Badge>
            </div>

            <div className="mt-3 flex items-center justify-between gap-2">
              <span className="text-xs text-muted">{humanize(d.type)}</span>
              {isLive ? (
                <span className="inline-flex items-center gap-1 text-xs text-success">
                  <Radio className="size-3.5 animate-pulse" />
                  live
                </span>
              ) : null}
            </div>

            {snapshot ? (
              <p className="mt-2 truncate font-mono text-xs text-foreground">
                {summarise(snapshot.reading)}
              </p>
            ) : (
              <p className="mt-2 text-xs text-muted">awaiting data…</p>
            )}
          </button>
        )
      })}
    </div>
  )
}
