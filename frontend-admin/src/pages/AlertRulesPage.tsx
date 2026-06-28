import { PageHeader } from '../components/layout/PageHeader'
import { Card } from '../components/ui/Card'
import { Badge } from '../components/ui/Badge'
import { LoadingState, ErrorState, StateBlock } from '../components/ui/StateBlock'
import { ApiError } from '../api/client'
import { useAlertRulesQuery } from '../features/alertRules/queries'
import { severityTone, humanize } from '../lib/format'

// Read-only alert-rule listing in step-15. CRUD forms with React Hook Form + Zod
// land in step-16.
export function AlertRulesPage() {
  const { data, isLoading, error, refetch } = useAlertRulesQuery({ limit: 50 })

  return (
    <>
      <PageHeader
        title="Alert Rules"
        description="Monitoring rules evaluated against incoming sensor data."
      />

      <Card className="p-0">
        {isLoading ? (
          <LoadingState />
        ) : error ? (
          <ErrorState
            message={
              error instanceof ApiError
                ? error.message
                : 'Failed to load alert rules'
            }
            onRetry={() => void refetch()}
          />
        ) : !data || data.rules.length === 0 ? (
          <StateBlock
            title="No alert rules yet"
            description="Create a rule through the API to see it here."
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-border text-xs uppercase tracking-wide text-muted">
                <tr>
                  <th className="px-4 py-3 font-medium">Name</th>
                  <th className="px-4 py-3 font-medium">Type</th>
                  <th className="px-4 py-3 font-medium">Severity</th>
                  <th className="px-4 py-3 font-medium">Scope</th>
                  <th className="px-4 py-3 font-medium">Enabled</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {data.rules.map((r) => (
                  <tr key={r.id} className="hover:bg-surface-raised">
                    <td className="px-4 py-3 text-foreground">{r.name}</td>
                    <td className="px-4 py-3 text-muted">{humanize(r.type)}</td>
                    <td className="px-4 py-3">
                      <Badge tone={severityTone(r.severity)}>
                        {r.severity}
                      </Badge>
                    </td>
                    <td className="px-4 py-3 font-mono text-xs text-muted">
                      {r.device_id || 'all devices'}
                    </td>
                    <td className="px-4 py-3">
                      <Badge tone={r.enabled ? 'success' : 'neutral'}>
                        {r.enabled ? 'enabled' : 'disabled'}
                      </Badge>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  )
}
