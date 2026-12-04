<script setup lang="ts">
import type { Deletion } from '@tandem/models/api'
import { elapsed } from '@tandem/common'
import { columnHelper, DataTable, ends, Page, palette, Panel, Person, Strip } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListAdminDeletionsQueryKey, getListAdminDeletionsUrl, listAdminDeletions, useListAdminDeletions } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Tabs, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../composables'
import { ResolveDialog } from './-components'

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()
const allows = useAccess()

const { data: listing } = useListAdminDeletions(() => ({ limit: 200 }))
const deletions = computed(() => listing.value?.items)

type View = Deletion['status'] | 'all'
const view = ref<View>('pending')
const table = useCollection({
  fetch: listAdminDeletions,
  key: getListAdminDeletionsQueryKey,
  url: getListAdminDeletionsUrl,
  params: () => ({ status: view.value === 'all' ? undefined : [view.value] }),
  sort: [{ id: 'requested_at', desc: true }],
})
const placeholder = usePlaceholder({ isPending: computed(() => table.pending), error: computed(() => table.error) }, () => t('deletions.empty'))
const list = computed(() => deletions.value ?? [])
const views = computed<Record<View, Deletion[]>>(() => ({
  pending: list.value.filter((deletion) => deletion.status === 'pending'),
  done: list.value.filter((deletion) => deletion.status === 'done'),
  rejected: list.value.filter((deletion) => deletion.status === 'rejected'),
  all: list.value,
}))
const month = new Date(new Date().getFullYear(), new Date().getMonth(), 1).getTime()
const summary = computed(() => {
  const pending = views.value.pending
  const oldest = Math.max(...pending.map((deletion) => elapsed(deletion.requested_at)))
  const handled = list.value.filter((deletion) => deletion.handled_at)
  const hours = handled.map((deletion) => (Date.parse(deletion.handled_at!) - Date.parse(deletion.requested_at)) / 3_600_000)
  const average = hours.length ? hours.reduce((sum, value) => sum + value, 0) / hours.length : null
  const recent = handled.filter((deletion) => Date.parse(deletion.handled_at!) >= month).length
  const rejected = views.value.rejected.length
  const asked = requests.value.reduce((sum, value) => sum + value, 0)
  return [
    {
      label: t('resolution.pending'),
      value: formats.integer(pending.length),
      detail: pending.length ? t('deletions.oldest', { n: formats.integer(oldest) }, oldest) : t('deletions.zero.pending'),
      ticks: { value: pending.length, total: list.value.length, labels: [t('deletions.queue', { n: formats.integer(pending.length) }), t('deletions.all', { n: formats.integer(list.value.length) })] as [string, string], color: 'var(--chart-2)' },
    },
    {
      label: t('deletions.weekly'),
      value: formats.integer(asked),
      detail: asked ? t('deletions.trend') : t('deletions.calm'),
      trend: { series: { key: 'requests', label: t('deletions.requests'), color: palette[0], mark: 'bar' as const, values: requests.value }, titles: weeks.value.map((start) => t('ui.week', { date: d(start, 'day') })), labels: ends(weeks.value.map((start) => d(start, 'week'))), format: formats.integer },
    },
    {
      label: t('deletions.average'),
      value: average === null ? '—' : average < 48 ? t('deletions.hours', { n: formats.decimal(average) }) : t('count.days', { n: formats.decimal(average / 24) }, Math.round(average / 24)),
      hint: t('deletions.span'),
      detail: average === null ? t('deletions.zero.average') : t('deletions.handled', { n: formats.integer(recent) }),
    },
    { label: t('resolution.rejected'), value: formats.integer(rejected), ratio: handled.length ? rejected / handled.length : null, detail: rejected ? t('deletions.of', { n: formats.integer(handled.length) }) : t('deletions.zero.rejected') },
  ]
})

const monday = (moment: Date) => {
  const day = new Date(moment.getFullYear(), moment.getMonth(), moment.getDate())
  day.setDate(day.getDate() - ((day.getDay() + 6) % 7))
  return day
}
const weeks = computed(() => Array.from({ length: 12 }, (_, index) => {
  const start = monday(new Date())
  start.setDate(start.getDate() - 7 * (11 - index))
  return start
}))
const requests = computed(() => weeks.value.map((start) => list.value.filter((deletion) => monday(new Date(deletion.requested_at)).getTime() === start.getTime()).length))

const handling = ref(false)
const target = ref<Deletion>()

function handle(deletion: Deletion) {
  target.value = deletion
  handling.value = true
}

const tones = { pending: 'orange', done: 'green', rejected: 'gray' } as const

const column = columnHelper<Deletion>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.person'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), enableSorting: false, meta: { muted: true } }),
  column.accessor('requested_at', { header: () => t('term.requested'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Badge, { variant: tones[getValue()], dot: true }, () => t(`resolution.${getValue()}`)), enableSorting: false }),
  column.accessor('handler', { header: () => t('term.handler'), cell: ({ getValue }) => getValue() ?? '—', enableSorting: false }),
  column.accessor('handled_at', {
    header: () => t('term.handled'),
    cell: ({ getValue }) => {
      const value = getValue()
      return value ? d(new Date(value), 'time') : '—'
    },
    meta: { muted: true },
  }),
  column.accessor('note', { header: () => t('term.note'), cell: ({ getValue }) => getValue() ?? '—', enableSorting: false, meta: { muted: true } }),
  column.display({
    id: 'handle',
    cell: ({ row }) => (row.original.status === 'pending' && allows({ permission: 'tandem.deletions.handle' }) ? h(Button, { size: 'xs', onClick: () => handle(row.original) }, () => t('ui.handle')) : null),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.deletions')" :description="t('deletions.note')">
    <Strip :items="summary" />

    <Panel :title="t('deletions.list')" flush lazy>
      <Tabs v-model="view" class="px-5 pb-3">
        <TabsList>
          <TabsTrigger v-for="key in ['pending', 'done', 'rejected', 'all'] as View[]" :key="key" :value="key">
            {{ key === 'all' ? t('ui.all') : t(`resolution.${key}`) }}
            <Badge variant="count">{{ formats.integer(key === 'all' ? (listing?.total ?? 0) : (listing?.facets.status?.[key] ?? 0)) }}</Badge>
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <DataTable
        :collection="table"
        name="deletions"
        :columns="columns"
      >
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <ResolveDialog v-if="target" v-model:open="handling" :deletion="target" />
  </Page>
</template>
