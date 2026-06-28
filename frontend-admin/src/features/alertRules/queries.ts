import { useQuery } from '@tanstack/react-query'
import { api, type ListAlertRulesParams } from '../../api/endpoints'

export const alertRuleKeys = {
  all: ['alert-rules'] as const,
  list: (params: ListAlertRulesParams) =>
    ['alert-rules', 'list', params] as const,
  detail: (id: string) => ['alert-rules', 'detail', id] as const,
}

export function useAlertRulesQuery(params: ListAlertRulesParams = {}) {
  return useQuery({
    queryKey: alertRuleKeys.list(params),
    queryFn: ({ signal }) => api.listAlertRules(params, signal),
  })
}

export function useAlertRuleQuery(id: string | undefined) {
  return useQuery({
    queryKey: alertRuleKeys.detail(id ?? ''),
    queryFn: ({ signal }) => api.getAlertRule(id as string, signal),
    enabled: Boolean(id),
  })
}
