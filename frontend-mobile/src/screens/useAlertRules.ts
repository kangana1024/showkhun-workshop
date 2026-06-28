import { useCallback, useEffect, useRef, useState } from '@lynx-js/react'

import { ApiError, api } from '../api/client.js'
import type { AlertRule, AlertSeverity } from '../api/types.js'

export type SeverityFilter = 'all' | AlertSeverity

export interface AlertRulesState {
  loading: boolean
  refreshing: boolean
  error: string | null
  rules: AlertRule[]
  severity: SeverityFilter
  setSeverity: (value: SeverityFilter) => void
  refresh: () => void
}

/**
 * useAlertRules loads the configured alert rules. The backend exposes alert
 * rules (the monitoring configuration) but no triggered-alert history endpoint,
 * so this is the source of truth for the alerts surface. Severity filtering is
 * applied client-side because the list endpoint filters by type/enabled/device
 * but not severity.
 */
export function useAlertRules(): AlertRulesState {
  const [allRules, setAllRules] = useState<AlertRule[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [severity, setSeverity] = useState<SeverityFilter>('all')

  const abortRef = useRef<AbortController | null>(null)

  const load = useCallback(async (isRefresh: boolean) => {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    if (isRefresh) setRefreshing(true)
    else setLoading(true)
    setError(null)
    try {
      const { rules } = await api.listAlertRules({ limit: 100 }, controller.signal)
      setAllRules(rules)
    } catch (err) {
      if (controller.signal.aborted) return
      const message = err instanceof ApiError ? err.message : 'failed to load alert rules'
      setError(message)
    } finally {
      if (!controller.signal.aborted) {
        setLoading(false)
        setRefreshing(false)
      }
    }
  }, [])

  useEffect(() => {
    void load(false)
    return () => abortRef.current?.abort()
  }, [load])

  const refresh = useCallback(() => void load(true), [load])

  const rules =
    severity === 'all'
      ? allRules
      : allRules.filter((r) => r.severity === severity)

  return {
    loading,
    refreshing,
    error,
    rules,
    severity,
    setSeverity,
    refresh,
  }
}
