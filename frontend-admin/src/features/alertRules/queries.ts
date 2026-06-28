import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type ListAlertRulesParams } from '../../api/endpoints'
import type {
  CreateAlertRuleRequest,
  UpdateAlertRuleRequest,
} from '../../api/types'
import { ApiError } from '../../api/client'
import { toast } from '../../stores/toast'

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

function reportMutationError(err: unknown, fallback: string) {
  toast.error(err instanceof ApiError ? err.message || fallback : fallback)
}

export function useCreateAlertRule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateAlertRuleRequest) => api.createAlertRule(body),
    onSuccess: (rule) => {
      void qc.invalidateQueries({ queryKey: alertRuleKeys.all })
      toast.success(`Rule “${rule.name}” created`)
    },
    onError: (err) => reportMutationError(err, 'Failed to create rule'),
  })
}

export function useUpdateAlertRule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateAlertRuleRequest }) =>
      api.updateAlertRule(id, body),
    onSuccess: (rule) => {
      void qc.invalidateQueries({ queryKey: alertRuleKeys.all })
      toast.success(`Rule “${rule.name}” updated`)
    },
    onError: (err) => reportMutationError(err, 'Failed to update rule'),
  })
}

export function useDeleteAlertRule() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.deleteAlertRule(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: alertRuleKeys.all })
    },
    onError: (err) => reportMutationError(err, 'Failed to delete rule'),
  })
}
