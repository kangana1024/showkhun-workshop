import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { LoadingState, ErrorState, StateBlock } from '../components/ui/StateBlock'
import { ApiError } from '../api/client'
import { useDevicesQuery } from '../features/devices/queries'
import { deviceStatusTone, humanize, formatDateTime } from '../lib/format'

// A read-only device table in step-15 against the real /api/v1/devices endpoint.
// The reusable sortable/filterable DataTable and full CRUD arrive in step-16.
export function DevicesPage() {
  const { data, isLoading, error, refetch } = useDevicesQuery({ limit: 50 })

  return (
    <>
      <PageHeader
        title="Devices"
        description="Registered devices from the platform registry."
      />

      <Card className="p-0">
        {isLoading ? (
          <LoadingState />
        ) : error ? (
          <ErrorState
            message={
              error instanceof ApiError ? error.message : 'Failed to load devices'
            }
            onRetry={() => void refetch()}
          />
        ) : !data || data.devices.length === 0 ? (
          <StateBlock
            title="No devices yet"
            description="Register a device through the API to see it here."
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-border text-xs uppercase tracking-wide text-muted">
                <tr>
                  <th className="px-4 py-3 font-medium">Device ID</th>
                  <th className="px-4 py-3 font-medium">Name</th>
                  <th className="px-4 py-3 font-medium">Type</th>
                  <th className="px-4 py-3 font-medium">Status</th>
                  <th className="px-4 py-3 font-medium">Enabled</th>
                  <th className="px-4 py-3 font-medium">Last seen</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {data.devices.map((d) => (
                  <tr key={d.id} className="hover:bg-surface-raised">
                    <td className="px-4 py-3 font-mono text-xs text-foreground">
                      {d.device_id}
                    </td>
                    <td className="px-4 py-3 text-foreground">{d.name}</td>
                    <td className="px-4 py-3 text-muted">
                      {humanize(d.type)}
                    </td>
                    <td className="px-4 py-3">
                      <Badge tone={deviceStatusTone(d.status)}>
                        {d.status}
                      </Badge>
                    </td>
                    <td className="px-4 py-3 text-muted">
                      {d.enabled ? 'Yes' : 'No'}
                    </td>
                    <td className="px-4 py-3 text-muted">
                      {formatDateTime(d.last_seen_at)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {data ? (
        <p className="mt-3 text-xs text-muted">
          Showing {data.devices.length} of {data.pagination.total} devices.
        </p>
      ) : null}
    </>
  )
}
