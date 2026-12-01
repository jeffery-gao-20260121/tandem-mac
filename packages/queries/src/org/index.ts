import type { Cohort, Prefix, Range, View } from '@tandem/models'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { request } from '../client'

const all = ['org'] as const

export const org = {
  all,
  overview: (namespace: MaybeRefOrGetter<Prefix>) =>
    queryOptions(() => ({
      queryKey: [...all, 'overview', toValue(namespace)] as const,
      queryFn: () => request('org.overview', { namespace: toValue(namespace) }),
    })),
  trend: (namespace: MaybeRefOrGetter<Prefix>, weeks = 8) =>
    queryOptions(() => ({
      queryKey: [...all, 'trend', toValue(namespace), weeks] as const,
      queryFn: () => request('org.trend', { namespace: toValue(namespace), weeks }),
    })),
  top: (namespace: MaybeRefOrGetter<Prefix>) =>
    queryOptions(() => ({
      queryKey: [...all, 'top', toValue(namespace)] as const,
      queryFn: () => request('org.top', { namespace: toValue(namespace) }),
    })),
  members: (namespace: MaybeRefOrGetter<Prefix>, range: MaybeRefOrGetter<Range>) =>
    queryOptions(() => ({
      queryKey: [...all, 'members', toValue(namespace), toValue(range)] as const,
      queryFn: () => request('org.members', { namespace: toValue(namespace), range: toValue(range) }),
      placeholderData: keepPreviousData,
    })),
  report: (email: MaybeRefOrGetter<string>, range: MaybeRefOrGetter<Range>) =>
    queryOptions(() => ({
      queryKey: [...all, 'report', toValue(email), toValue(range)] as const,
      queryFn: () => request('org.report', { email: toValue(email), range: toValue(range) }),
      placeholderData: keepPreviousData,
    })),
  breakdown: (namespace: MaybeRefOrGetter<Prefix>, range: MaybeRefOrGetter<Range>) =>
    queryOptions(() => ({
      queryKey: [...all, 'breakdown', toValue(namespace), toValue(range)] as const,
      queryFn: () => request('org.breakdown', { namespace: toValue(namespace), range: toValue(range) }),
      placeholderData: keepPreviousData,
    })),
  cohort: (namespace: MaybeRefOrGetter<Prefix>, kind: MaybeRefOrGetter<Cohort>) =>
    queryOptions(() => ({
      queryKey: [...all, 'cohort', toValue(namespace), toValue(kind)] as const,
      queryFn: () => request('org.cohort', { namespace: toValue(namespace), kind: toValue(kind) }),
    })),
  export: () =>
    mutationOptions({
      mutationFn: (input: { namespace: Prefix; view: View; range?: Range }) => request('org.export', input),
    }),
}
