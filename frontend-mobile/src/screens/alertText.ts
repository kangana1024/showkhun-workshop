import type { AlertOperator, AlertRule } from '../api/types.js'
import { humanize } from '../ui/format.js'

const OPERATOR_TEXT: Record<AlertOperator, string> = {
  gt: '>',
  gte: '≥',
  lt: '<',
  lte: '≤',
  eq: '=',
  neq: '≠',
}

/**
 * describeCondition renders a human-readable summary of a rule's condition
 * based on its type. All values are app-formatted (numbers, known operators),
 * never raw markup.
 */
export function describeCondition(rule: AlertRule): string {
  const c = rule.condition
  switch (rule.type) {
    case 'threshold': {
      if (!c.metric || !c.operator) return 'Threshold rule'
      const op = OPERATOR_TEXT[c.operator] ?? c.operator
      return `${humanize(c.metric)} ${op} ${c.value ?? 0}`
    }
    case 'offline': {
      const seconds = c.offline_after_seconds ?? 0
      const minutes = Math.round(seconds / 60)
      return `No data for ${minutes >= 1 ? `${minutes}m` : `${seconds}s`}`
    }
    case 'anomaly': {
      const z = c.zscore_threshold ?? 0
      return `${c.metric ? humanize(c.metric) : 'Metric'} z-score > ${z}`
    }
    default:
      return 'Alert rule'
  }
}

/** scopeText describes which devices a rule applies to. */
export function scopeText(rule: AlertRule): string {
  return rule.device_id ? `Device ${rule.device_id}` : 'All devices'
}
