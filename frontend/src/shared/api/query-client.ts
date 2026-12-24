import { QueryClient } from '@tanstack/react-query'
import { ApiError } from './http'

const isTemporary = (error: Error) =>
  error instanceof ApiError && (error.status === 0 || error.status === 503)

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1_000,
      retry: (failures, error) => failures < 2 && isTemporary(error),
    },
  },
})
