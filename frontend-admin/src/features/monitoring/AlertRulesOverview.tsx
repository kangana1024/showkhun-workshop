import { Card, CardHeader } from '../../components/ui/Card'
import { Badge } from '../../components/ui/Badge'
import { LoadingState, ErrorState } from '../../components/ui/StateBlock'
import { ApiError } from '../../api/client'
import {
  ALERT_RULE_TYPES,
  ALERT_SEVERITIES,
  type AlertRule,
} from '../../api/types'
import { humanize, severityTone } from '../../lib/format'
import { useAlertRulesQuery } from '../alertRules/queries'

function countBy<K extends string>(
  rules: AlertRule[],
  pick: (r: AlertRule) => K,
  keys: readonly K[],
): Record<K, number> {
  const out = Object.fromEntries(keys.map((k) => [k, 0])) as Record<K, number>
  for (const r of rules) out[pick(r)] += 1
  return out
}

/** Compact breakdown of the configured alert rules by severity and type. Pulls
 * up to 100 rules (the page cap) — enough for an at-a-glance overview. */
export function AlertRulesOverview() {
  const { data, isLoading, error, refetch } = useAlertRulesQuery({ limit: 100 })

  return (
    <Card>
      <CardHeader
        title="Alert rules"
        subtitle="Configured monitoring rules at a glance."
      />
      {isLoading ? (
        <LoadingState />
      ) : error ? (
        <ErrorState
          message={
            error instanceof ApiError ? error.message : 'Failed to load rules'
          }
          onRetry={() => void refetch()}
        />
      ) : !data || data.rules.length === 0 ? (
        <p className="py-6 text-center text-sm text-muted">
          No alert rules configured.
        </p>
      ) : (
        <div className="space-y-4">
          <div>
            <p className="mb-2 text-xs uppercase tracking-wide text-muted">
              By severity
            </p>
            <div className="flex flex-wrap gap-2">
              {(() => {
                const bySeverity = countBy(
                  data.rules,
                  (r) => r.severity,
                  ALERT_SEVERITIES,
                )
                return ALERT_SEVERITIES.map((s) => (
                  <Badge key={s} tone={severityTone(s)}>
                    {s}: {bySeverity[s]}
                  </Badge>
                ))
              })()}
            </div>
          </div>
          <div>
            <p className="mb-2 text-xs uppercase tracking-wide text-muted">
              By type
            </p>
            <div className="flex flex-wrap gap-2">
              {(() => {
                const byType = countBy(
                  data.rules,
                  (r) => r.type,
                  ALERT_RULE_TYPES,
                )
                return ALERT_RULE_TYPES.map((t) => (
                  <Badge key={t}>
                    {humanize(t)}: {byType[t]}
                  </Badge>
                ))
              })()}
            </div>
          </div>
        </div>
      )}
    </Card>
  )
}
