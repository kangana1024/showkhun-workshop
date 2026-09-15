import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type ListUsersParams } from '../../api/endpoints'
import type { CreateUserRequest, UpdateUserRequest } from '../../api/types'
import { ApiError } from '../../api/client'
import { toast } from '../../stores/toast'

export const userKeys = {
  all: ['users'] as const,
  list: (params: ListUsersParams) => ['users', 'list', params] as const,
}

export function useUsersQuery(params: ListUsersParams = {}) {
  return useQuery({
    queryKey: userKeys.list(params),
    queryFn: ({ signal }) => api.listUsers(params, signal),
  })
}

function reportMutationError(err: unknown, fallback: string) {
  if (err instanceof ApiError) {
    toast.error(err.message || fallback)
  } else {
    toast.error(fallback)
  }
}

export function useCreateUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: CreateUserRequest) => api.createUser(body),
    onSuccess: (user) => {
      void qc.invalidateQueries({ queryKey: userKeys.all })
      toast.success(`User “${user.username}” created`)
    },
    onError: (err) => reportMutationError(err, 'Failed to create user'),
  })
}

export function useUpdateUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: UpdateUserRequest }) =>
      api.updateUser(id, body),
    onSuccess: (user) => {
      void qc.invalidateQueries({ queryKey: userKeys.all })
      toast.success(`User “${user.username}” updated`)
    },
    onError: (err) => reportMutationError(err, 'Failed to update user'),
  })
}

export function useDeleteUser() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.deleteUser(id),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: userKeys.all })
    },
    onError: (err) => reportMutationError(err, 'Failed to delete user'),
  })
}
