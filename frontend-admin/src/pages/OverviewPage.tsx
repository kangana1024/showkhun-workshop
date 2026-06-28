import { Link } from 'react-router'
import { HardDrive, BellRing, Wifi, WifiOff } from 'lucide-react'
import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { LoadingState, ErrorState } from '../components/ui/StateBlock'
import { ApiError } from '../api/client'
import { useDevicesQuery } from '../features/devices/queries'
import { useAlertRulesQuery } from '../features/alertRules/queries'

function Stat({
  label,
  value,
  icon,
  to,
}: {
  label: string
  value: number | string
  icon: React.ReactNode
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

export function OverviewPage() {
  const devicesQ = useDevicesQuery({ limit: 100 })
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

  return (
    <>
      <PageHeader
        title="Overview"
        description="A snapshot of the device fleet and alerting configuration."
      />

      {isLoading ? (
        <LoadingState />
      ) : error ? (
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
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <Stat
            label="Total devices"
            value={devicesQ.data?.pagination.total ?? 0}
            icon={<HardDrive className="size-4" />}
            to="/devices"
          />
          <Stat
            label="Online"
            value={onlineQ.data?.pagination.total ?? 0}
            icon={<Wifi className="size-4" />}
            to="/devices?status=online"
          />
          <Stat
            label="Not online"
            value={
              (devicesQ.data?.pagination.total ?? 0) -
              (onlineQ.data?.pagination.total ?? 0)
            }
            icon={<WifiOff className="size-4" />}
          />
          <Stat
            label="Alert rules"
            value={`${enabledRulesQ.data?.pagination.total ?? 0} / ${rulesQ.data?.pagination.total ?? 0}`}
            icon={<BellRing className="size-4" />}
            to="/alert-rules"
          />
        </div>
      )}
    </>
  )
}
