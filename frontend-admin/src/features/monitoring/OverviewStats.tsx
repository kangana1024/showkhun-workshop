import { Link } from 'react-router'
import { HardDrive, BellRing, Wifi, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import { Card } from '../../components/ui/Card'
import { LoadingState, ErrorState } from '../../components/ui/StateBlock'
import { ApiError } from '../../api/client'
import { useDevicesQuery } from '../devices/queries'
import { useAlertRulesQuery } from '../alertRules/queries'

function Stat({
  label,
  value,
  icon,
  to,
}: {
  label: string
  value: number | string
  icon: ReactNode
  to?: string
}) {
  const body = (
    <Card className="transition-colors hover:border-brand">
      <div className="flex items-center justify-between">
        <span className="text-sm text-muted">{label}</span>
        <span className="text-muted">{icon}</span>
      </div>
      <p className="mt-2 text-2xl font-semibold text-foreground">{value}</p>
    </Card>
  )
  return to ? <Link to={to}>{body}</Link> : body
}

/** System overview cards shared by the Overview and Monitoring pages. Each card
 * is a cheap count-only query (limit 1) so the totals come from pagination
 * metadata without fetching whole pages. */
export function OverviewStats() {
  const devicesQ = useDevicesQuery({ limit: 1 })
  const onlineQ = useDevicesQuery({ status: 'online', limit: 1 })
  const rulesQ = useAlertRulesQuery({ limit: 1 })
  const enabledRulesQ = useAlertRulesQuery({ enabled: true, limit: 1 })

  const isLoading =
    devicesQ.isLoading ||
    onlineQ.isLoading ||
    rulesQ.isLoading ||
    enabledRulesQ.isLoading
  const error =
    devicesQ.error ?? onlineQ.error ?? rulesQ.error ?? enabledRulesQ.error

  if (isLoading) return <LoadingState />
  if (error) {
    return (
      <ErrorState
        message={
          error instanceof ApiError ? error.message : 'Failed to load overview'
        }
        onRetry={() => {
          void devicesQ.refetch()
          void onlineQ.refetch()
          void rulesQ.refetch()
          void enabledRulesQ.refetch()
        }}
      />
    )
  }

  const total = devicesQ.data?.pagination.total ?? 0
  const online = onlineQ.data?.pagination.total ?? 0

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <Stat
        label="Total devices"
        value={total}
        icon={<HardDrive className="size-4" />}
        to="/devices"
      />
      <Stat
        label="Online"
        value={online}
        icon={<Wifi className="size-4" />}
        to="/devices?status=online"
      />
      <Stat
        label="Not online"
        value={Math.max(0, total - online)}
        icon={<WifiOff className="size-4" />}
      />
      <Stat
        label="Alert rules (enabled / total)"
        value={`${enabledRulesQ.data?.pagination.total ?? 0} / ${rulesQ.data?.pagination.total ?? 0}`}
        icon={<BellRing className="size-4" />}
        to="/alert-rules"
      />
    </div>
  )
}
