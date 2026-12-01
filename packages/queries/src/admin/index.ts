import type { Decision, Filter, Import, Input, Path, Period, Person, Prefix, Price } from '@tandem/models'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, mutationOptions, queryOptions } from '@tanstack/vue-query'
import { toValue } from 'vue'
import { invalidate, request } from '../client'

const all = ['admin'] as const

export const admin = {
  all,
  namespaces: () =>
    queryOptions({
      queryKey: [...all, 'namespaces'] as const,
      queryFn: () => request('admin.namespaces'),
    }),
  grants: (namespace: MaybeRefOrGetter<Prefix>) =>
    queryOptions(() => ({
      queryKey: [...all, 'grants', toValue(namespace)] as const,
      queryFn: () => request('admin.grants', { namespace: toValue(namespace) }),
    })),
  policies: (namespace: MaybeRefOrGetter<Prefix>) =>
    queryOptions(() => ({
      queryKey: [...all, 'policies', toValue(namespace)] as const,
      queryFn: () => request('admin.policies', { namespace: toValue(namespace) }),
    })),
  people: () =>
    queryOptions({
      queryKey: [...all, 'people'] as const,
      queryFn: () => request('admin.people'),
    }),
  tokens: () =>
    queryOptions({
      queryKey: [...all, 'tokens'] as const,
      queryFn: () => request('admin.tokens'),
    }),
  pricing: () =>
    queryOptions({
      queryKey: [...all, 'pricing'] as const,
      queryFn: () => request('admin.pricing'),
    }),
  deletions: () =>
    queryOptions({
      queryKey: [...all, 'deletions'] as const,
      queryFn: () => request('admin.deletions'),
    }),
  silence: () =>
    queryOptions({
      queryKey: [...all, 'silence'] as const,
      queryFn: () => request('admin.silence'),
    }),
  audit: (filter: MaybeRefOrGetter<Filter>) =>
    queryOptions(() => ({
      queryKey: [...all, 'audit', toValue(filter)] as const,
      queryFn: () => request('admin.audit', toValue(filter)),
      placeholderData: keepPreviousData,
    })),
  save: () =>
    mutationOptions({
      mutationFn: (person: Person) => request('admin.person', person),
      onSuccess: invalidate([...all, 'people'], [...all, 'tokens'], ['org']),
    }),
  preview: () =>
    mutationOptions({
      mutationFn: (input: Import) => request('admin.preview', input),
    }),
  import: () =>
    mutationOptions({
      mutationFn: (input: Import) => request('admin.import', input),
      onSuccess: invalidate([...all, 'people'], [...all, 'tokens'], ['org']),
    }),
  revoke: () =>
    mutationOptions({
      mutationFn: (id: string) => request('admin.revoke', { id }),
      onSuccess: invalidate([...all, 'tokens']),
    }),
  namespace: () =>
    mutationOptions({
      mutationFn: (input: Input<'admin.namespace'>) => request('admin.namespace', input),
      onSuccess: invalidate([...all, 'namespaces']),
    }),
  dissolve: () =>
    mutationOptions({
      mutationFn: (namespace: Path) => request('admin.dissolve', { namespace }),
      onSuccess: invalidate([...all, 'namespaces']),
    }),
  grant: () =>
    mutationOptions({
      mutationFn: (input: Input<'admin.grant'>) => request('admin.grant', input),
      onSuccess: invalidate([...all, 'grants'], [...all, 'namespaces'], ['me']),
    }),
  withdraw: () =>
    mutationOptions({
      mutationFn: (input: Input<'admin.withdraw'>) => request('admin.withdraw', input),
      onSuccess: invalidate([...all, 'grants'], [...all, 'namespaces'], ['me']),
    }),
  configure: () =>
    mutationOptions({
      mutationFn: (input: Input<'admin.policy'>) => request('admin.policy', input),
      onSuccess: invalidate([...all, 'policies'], [...all, 'namespaces']),
    }),
  inherit: () =>
    mutationOptions({
      mutationFn: (input: Input<'admin.inherit'>) => request('admin.inherit', input),
      onSuccess: invalidate([...all, 'policies'], [...all, 'namespaces']),
    }),
  price: () =>
    mutationOptions({
      mutationFn: (price: Price) => request('admin.price', price),
      onSuccess: invalidate([...all, 'pricing']),
    }),
  recompute: () =>
    mutationOptions({
      mutationFn: (period: Period) => request('admin.recompute', period),
      onSuccess: invalidate(['me'], ['org']),
    }),
  decide: () =>
    mutationOptions({
      mutationFn: (decision: Decision) => request('admin.decide', decision),
      onSuccess: invalidate([...all, 'deletions'], [...all, 'people'], ['org']),
    }),
}
