import type { QueryClient, QueryKey } from '@tanstack/vue-query'
import type { MaybeRefOrGetter } from 'vue'
import { keepPreviousData, useInfiniteQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { computed, reactive, ref, toValue } from 'vue'

export interface Collection<T = unknown> {
  items: T[]
  next_cursor: string | null
  total: number
  facets: Record<string, Record<string, number>>
}

export interface Listing {
  limit?: number
  cursor?: string
  sort?: string
  q?: string
  format?: 'json' | 'csv'
}

type Fetch = (params: never, init?: RequestInit) => Promise<Collection>
type Order = Array<{ id: string; desc: boolean }>

interface Options<F extends Fetch> {
  fetch: F
  key: (params: NoInfer<Parameters<F>[0]>) => QueryKey
  url: (params: NoInfer<Parameters<F>[0]>) => string
  params?: MaybeRefOrGetter<NoInfer<Omit<NonNullable<Parameters<F>[0]>, keyof Listing>>>
  sort?: Order
  limit?: number
  exportable?: MaybeRefOrGetter<boolean>
}

function listing(params: object | undefined, sorting: Order, filters: Array<{ id: string; value: unknown }>, search: string, limit = 50): Listing {
  const order = sorting[0]
  return {
    ...params,
    ...Object.fromEntries(filters.map((filter) => [filter.id, ([] as unknown[]).concat(filter.value)])),
    ...(search ? { q: search } : {}),
    ...(order ? { sort: `${order.desc ? '-' : ''}${order.id}` } : {}),
    limit,
  }
}

function paged<F extends Fetch>(options: Options<F>, query: () => Listing) {
  return {
    queryKey: [...options.key(query() as Parameters<F>[0]), 'collection'],
    queryFn: ({ pageParam, signal }: { pageParam: string; signal: AbortSignal }) => options.fetch({ ...query(), ...(pageParam ? { cursor: pageParam } : {}) } as never, { signal }) as Promise<Awaited<ReturnType<F>>>,
    initialPageParam: '',
    getNextPageParam: (page: Collection) => page.next_cursor || undefined,
  }
}

export function prefetchCollection<F extends Fetch>(client: QueryClient, options: Options<F>) {
  return client.prefetchInfiniteQuery(paged(options, () => listing(toValue(options.params), options.sort ?? [], [], '', options.limit)))
}

export function useCollection<F extends Fetch>(options: Options<F>) {
  type Page = Awaited<ReturnType<F>>
  type Item = Page['items'][number]

  const sorting = ref(options.sort ?? [])
  const filters = ref<Array<{ id: string; value: unknown }>>([])
  const search = ref('')
  const typed = refDebounced(search, 300)

  const query = computed(() => listing(toValue(options.params), sorting.value, filters.value, typed.value, options.limit))

  const result = useInfiniteQuery({
    ...paged(options, () => query.value),
    queryKey: computed(() => paged(options, () => query.value).queryKey),
    placeholderData: keepPreviousData,
  })

  const pages = computed(() => result.data.value?.pages ?? [])
  const first = computed(() => pages.value[0])
  const more = computed(() => !!result.hasNextPage.value && !result.isPlaceholderData.value)

  return reactive({
    sorting,
    filters,
    search,
    pages,
    items: computed(() => pages.value.flatMap((page): Item[] => page.items)),
    total: computed(() => first.value?.total),
    facets: computed<Collection['facets']>(() => first.value?.facets ?? {}),
    more,
    loading: computed(() => result.isFetching.value),
    stale: computed(() => result.isPlaceholderData.value),
    pending: result.isPending,
    error: result.error,
    next: () => {
      if (more.value && !result.isFetchingNextPage.value) void result.fetchNextPage()
    },
    download: computed(() => (toValue(options.exportable ?? true) ? () => window.location.assign(options.url({ ...query.value, limit: undefined, format: 'csv' } as Parameters<F>[0])) : undefined)),
  })
}
