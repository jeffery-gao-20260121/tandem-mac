import type { Me } from '@tandem/models/api'
import type { QueryClient } from '@tanstack/vue-query'
import { hashKey } from '@tanstack/vue-query'
import { getGetMeQueryKey } from '../api'

export function reset(client: QueryClient, me: Me) {
  const key = getGetMeQueryKey()
  client.setQueryData(key, me)
  return client.resetQueries({ predicate: (query) => query.queryHash !== hashKey(key) })
}
