import { MutationCache, QueryCache, QueryClient } from '@tanstack/vue-query'
import { status } from '../errors'

const retriable = (error: Error) => (status(error) ?? 500) >= 500

export function createQueryClient(notify: (error: Error) => void) {
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({
      onError: (error, query) => {
        if (query.state.data !== undefined) notify(error)
      },
    }),
    mutationCache: new MutationCache({
      onError: (error, _variables, _result, mutation) => {
        if (!mutation.meta?.quiet) notify(error)
      },
      onSuccess: (_data, _variables, _result, mutation) => (mutation.meta?.invalidate === false ? undefined : client.invalidateQueries()),
    }),
    defaultOptions: {
      queries: { staleTime: 30_000, retry: (failures, error) => failures < 2 && retriable(error) },
    },
  })
  return client
}
