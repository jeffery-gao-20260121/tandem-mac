import type { Range } from '@tandem/models'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions, skipToken } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['me'] as const

export const me = {
  all,
  user: () =>
    queryOptions({
      queryKey: [...all, 'user'] as const,
      queryFn: () => request('me.user'),
      staleTime: Number.POSITIVE_INFINITY,
      retry: false,
    }),
  report: (range: MaybeRefOrGetter<Range>) =>
    queryOptions(() => ({
      queryKey: [...all, 'report', toValue(range)] as const,
      queryFn: () => request('me.report', { range: toValue(range) }),
      placeholderData: keepPreviousData,
    })),
  sessions: (range: MaybeRefOrGetter<Range>, page: MaybeRefOrGetter<number>) =>
    queryOptions(() => ({
      queryKey: [...all, 'sessions', toValue(range), toValue(page)] as const,
      queryFn: () => request('me.sessions', { range: toValue(range), page: toValue(page) }),
      placeholderData: keepPreviousData,
    })),
  devices: () =>
    queryOptions({
      queryKey: [...all, 'devices'] as const,
      queryFn: () => request('me.devices'),
    }),
  plugin: () =>
    queryOptions({
      queryKey: [...all, 'plugin'] as const,
      queryFn: () => request('me.plugin'),
    }),
  shares: () =>
    queryOptions({
      queryKey: [...all, 'shares'] as const,
      queryFn: () => request('me.shares'),
    }),
  share: (id: MaybeRefOrGetter<string | undefined>) =>
    queryOptions(() => {
      const value = toValue(id)
      return {
        queryKey: [...all, 'shares', value] as const,
        queryFn: value
          ? async ({ client }) => {
              const share = await request('me.share', { id: value })
              await client.invalidateQueries({ queryKey: [...all, 'shares'], exact: true })
              return share
            }
          : skipToken,
      }
    }),
  code: () =>
    mutationOptions({
      mutationFn: () => request('me.code'),
    }),
  revoke: () =>
    mutationOptions({
      mutationFn: (id: string) => request('me.revoke', { id }),
      onSuccess: invalidate([...all, 'devices']),
    }),
  erase: () =>
    mutationOptions({
      mutationFn: () => request('me.erase'),
      onSuccess: invalidate([...all, 'plugin']),
    }),
  logout: () =>
    mutationOptions({
      mutationFn: () => request('auth.logout'),
      onSettled: (_data, _error, _input, _result, { client }) => client.clear(),
    }),
}
