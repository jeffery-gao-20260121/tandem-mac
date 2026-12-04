<script setup lang="ts">
import type { Share } from '@tandem/models/api'
import { Inbox } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Board, columnHelper, Confirm, DataTable, Page, Panel, Person, Strip } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { getListReceivedSharesQueryKey, useGetReceivedShare, useListReceivedShares, useListSentShares, useWithdrawSentShare } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { Tabs, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { useQueryClient } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Personal } from '../../../components'

const route = getRouteApi('/_shell/me/shares')
const search = route.useSearch()
const navigate = route.useNavigate()
const queryClient = useQueryClient()

const { t, d } = useI18n()
const formats = useFormats()

const { data: inboxPage } = useListReceivedShares({ limit: 200 })
const { data: sentPage, isPending, error } = useListSentShares({ limit: 200 })
const received = computed(() => inboxPage.value?.items)
const sent = computed(() => sentPage.value?.items)
const { data: selected, isSuccess: opened } = useGetReceivedShare(() => search.value.share, { query: { enabled: computed(() => search.value.share !== '') } })
const { mutate: withdraw } = useWithdrawSentShare()

const placeholder = usePlaceholder({ isPending, error }, () => t('shares.none'))
const unread = computed(() => (received.value ?? []).filter((share) => !share.read_at).length)
const inbox = computed(() => (received.value ?? []).filter((share) => search.value.filter === 'all' || !share.read_at))
const tabs = computed(() => [
  { value: 'all' as const, label: t('ui.all'), count: formats.integer(received.value?.length ?? 0) },
  { value: 'unread' as const, label: t('shares.unread'), count: formats.integer(unread.value) },
])
const tiles = computed(() => {
  const list = received.value ?? []
  const shared = sent.value ?? []
  const senders = new Set(list.map((share) => share.name)).size
  const read = list.length - unread.value
  const seen = shared.filter((share) => share.read_at).length
  return [
    {
      label: t('shares.kpis.received'),
      value: formats.integer(list.length),
      detail: t('shares.kpis.from', { n: formats.integer(senders) }, senders),
      parts: [
        { label: t('shares.scale.read'), value: read, detail: formats.integer(read) },
        { label: t('shares.scale.unread'), value: unread.value, detail: formats.integer(unread.value) },
      ],
    },
    {
      label: t('shares.kpis.unread'),
      value: formats.integer(unread.value),
      detail: t('shares.kpis.waiting'),
      quota: { value: unread.value, total: list.length, labels: [t('shares.scale.pending', { n: formats.integer(unread.value) }), t('shares.scale.total', { n: formats.integer(list.length) })] as [string, string] },
    },
    {
      label: t('shares.kpis.sent'),
      value: formats.integer(shared.length),
      detail: t('shares.kpis.seen', { n: formats.integer(seen) }),
      ticks: { value: seen, total: shared.length, labels: [t('shares.scale.seen', { n: formats.integer(seen) }), t('shares.scale.total', { n: formats.integer(shared.length) })] as [string, string] },
    },
  ]
})
const week = (share: Share) => t('shares.week', { date: d(midnight(share.week_start), 'day') })

const confirming = ref(false)
const target = ref<Share>()

function ask(share: Share) {
  target.value = share
  confirming.value = true
}

watch(opened, (value) => value && queryClient.invalidateQueries({ queryKey: getListReceivedSharesQueryKey() }))

const column = columnHelper<Share>()
const columns = column.columns([
  column.accessor('week_start', { header: () => t('shares.period'), cell: ({ row }) => h('span', { class: 'font-medium' }, week(row.original)) }),
  column.accessor('manager_name', { header: () => t('term.manager'), cell: ({ row }) => h(Person, { name: row.original.manager_name }) }),
  column.accessor('created_at', { header: () => t('shares.submitted'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('read_at', {
    header: () => t('term.status'),
    cell: ({ getValue }) => {
      const value = getValue()
      return h(Badge, { variant: value ? 'gray' : 'blue', dot: !value }, () => (value ? t('shares.seen', { time: d(new Date(value), 'time') }) : t('shares.unread')))
    },
  }),
  column.display({
    id: 'withdraw',
    cell: ({ row }) => h(Personal, null, { default: ({ disabled }: { disabled: boolean }) => h(Button, { variant: 'outline', size: 'xs', disabled, onClick: () => ask(row.original) }, () => t('shares.withdraw')) }),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.me.shares')" :description="t('shares.description')">
    <Strip v-if="received && sent" :items="tiles" />

    <Board v-if="received?.length" class="items-start xl:grid-cols-[1fr_1.5fr]">
      <Panel :title="t('shares.inbox')" :message="inbox.length ? undefined : t('ui.empty')">
        <template #actions>
          <Tabs :model-value="search.filter" @update:model-value="(filter) => navigate({ search: (previous) => ({ ...previous, filter: filter as typeof search.filter }), replace: true })">
            <TabsList class="h-8">
              <TabsTrigger v-for="tab in tabs" :key="tab.value" :value="tab.value" class="px-2.5 text-xs">
                {{ tab.label }}
                <Badge variant="count">
                  {{ tab.count }}
                </Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <ul class="-mx-2 space-y-1">
          <li v-for="share in inbox" :key="share.id">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-3 rounded-lg px-2 py-2.5 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              :class="{ 'bg-primary/8 hover:bg-primary/8': share.id === search.share }"
              :aria-current="share.id === search.share"
              @click="navigate({ search: (previous) => ({ ...previous, share: share.id }), replace: true })"
            >
              <Person :name="share.name" :detail="`${week(share)} · ${d(new Date(share.created_at), 'time')}`" />
              <Badge :variant="share.read_at ? 'gray' : 'blue'" :dot="!share.read_at">
                {{ share.read_at ? t('shares.read') : t('shares.unread') }}
              </Badge>
            </button>
          </li>
        </ul>
      </Panel>
      <Panel v-if="selected" :title="t('shares.author', { name: selected.name })">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ week(selected) }} · {{ t('shares.at', { time: d(new Date(selected.created_at), 'time') }) }}</span>
        </template>
        <article class="leading-relaxed whitespace-pre-wrap">{{ selected.content }}</article>
      </Panel>
      <Empty v-else class="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Inbox />
          </EmptyMedia>
          <EmptyTitle>{{ t('shares.pick') }}</EmptyTitle>
          <EmptyDescription>{{ t('shares.mark') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
    </Board>

    <Panel :title="t('shares.sent')" :description="sent?.length ? undefined : placeholder" flush>
      <DataTable v-if="sent?.length" :columns="columns" :data="sent" :sortable="false" />
    </Panel>

    <Confirm v-model:open="confirming" :title="target ? t('shares.confirm.title', { week: week(target) }) : ''" :description="t('shares.confirm.detail')" :action="t('shares.withdraw')" @confirm="target && withdraw({ id: target.id })" />
  </Page>
</template>
