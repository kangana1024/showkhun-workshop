import { useQuery } from '@tanstack/react-query'
import { api, type ReadingsParams } from '../../api/endpoints'

export const readingKeys = {
  device: (deviceId: string, params: ReadingsParams) =>
    ['readings', deviceId, params] as const,
}

export function useReadingsQuery(
  deviceId: string | undefined,
  params: ReadingsParams,
) {
  return useQuery({
    queryKey: readingKeys.device(deviceId ?? '', params),
    queryFn: ({ signal }) =>
      api.getReadings(deviceId as string, params, signal),
    enabled: Boolean(deviceId),
  })
}
