<script setup lang="ts">
import type { Price } from '@tandem/models/api'
import { CircleAlert, RefreshCw } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel, Strip } from '@tandem/components'
import { useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListSystemPricesQueryKey, getListSystemPricesUrl, listSystemPrices, useListSystemPrices } from '@tandem/queries/api'
import { Alert, AlertDescription, AlertTitle } from '@tandem/shadcn/components/alert'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RecomputeDialog } from './-components'

const { t, n, d } = useI18n()
const formats = useFormats()

const { data: summary } = useListSystemPrices(() => ({ limit: 200 }))
const table = useCollection({ fetch: listSystemPrices, key: getListSystemPricesQueryKey, url: getListSystemPricesUrl, sort: [{ id: 'turns', desc: true }] })
const missing = computed(() => (summary.value?.items ?? []).filter((item) => !item.priced))

const metrics = computed(() => {
  const items = summary.value?.items ?? []
  const total = summary.value?.total ?? 0
  const priced = summary.value?.facets.priced?.true ?? 0
  const open = summary.value?.facets.priced?.false ?? 0
  const waiting = items.filter((item) => item.priced).reduce((sum, item) => sum + item.unpriced, 0)
  const seen = t('prices.seen', { n: formats.integer(total) })
  return [
    { label: t('prices.used'), value: formats.integer(total), detail: t('prices.source') },
    { label: t('prices.priced'), value: formats.integer(priced), ticks: { value: priced, total, labels: [t('prices.done', { n: formats.integer(priced) }), seen] as [string, string] }, detail: open ? t('prices.zero') : t('prices.covered') },
    { label: t('prices.unpriced'), value: formats.integer(open), ticks: { value: open, total, labels: [t('prices.open', { n: formats.integer(open) }), seen] as [string, string], color: 'var(--chart-4)' }, detail: open ? t('prices.add') : t('prices.covered') },
    { label: t('prices.waiting'), value: formats.integer(waiting), hint: t('prices.stale'), detail: waiting ? t('prices.stale') : t('prices.settled') },
  ]
})

const placeholder = usePlaceholder({ isPending: computed(() => table.pending), error: computed(() => table.error) }, () => t('prices.empty'))

const recomputing = ref(false)

const rate = (value: number | null) => (value === null ? '—' : n(value, 'currency'))

const column = columnHelper<Price>()
const columns = column.columns([
  column.accessor('model', {
    header: () => t('term.model'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h('code', { class: 'font-medium' }, row.original.model),
        row.original.priced ? null : h(Badge, { variant: 'orange' }, () => t('prices.state.false')),
      ]),
  }),
  column.accessor((price) => String(price.priced), { id: 'priced', header: () => t('prices.price'), enableSorting: false, meta: { hidden: true, facet: (value: string) => t(`prices.state.${value}`) } }),
  column.accessor((price) => price.langfuse_model ?? '', {
    id: 'langfuse_model',
    header: () => t('prices.langfuse'),
    cell: ({ row }) =>
      row.original.langfuse_model
        ? h('span', { class: 'flex flex-col', title: row.original.match_pattern }, [
            h('code', row.original.langfuse_model),
            h('span', { class: 'text-xs text-muted-foreground' }, row.original.scope ? t(`prices.scope.${row.original.scope}`) : ''),
          ])
        : h('span', { class: 'text-muted-foreground' }, t('prices.none')),
    enableSorting: false,
    meta: { from: '2xl' },
  }),
  column.accessor('input', { header: () => t('term.input'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { align: 'end' } }),
  column.accessor('output', { header: () => t('term.output'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { align: 'end' } }),
  column.accessor('cache_read', { header: () => t('term.read'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { align: 'end', from: '3xl' } }),
  column.accessor('cache_write_5m', { header: () => t('term.short'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { align: 'end', from: '4xl' } }),
  column.accessor('cache_write_1h', { header: () => t('term.long'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { align: 'end', from: '4xl' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('unpriced', { header: () => t('prices.waiting'), cell: ({ getValue }) => formats.integer(getValue()), enableSorting: false, meta: { align: 'end', hidden: true } }),
  column.accessor('seen_at', { header: () => t('term.last'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true, from: '5xl' } }),
])
</script>

<template>
  <Page :title="t('shell.pages.system.prices')" :description="t('prices.note')">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="recomputing = true">
        <RefreshCw class="text-muted-foreground" />
        {{ t('prices.recompute') }}
      </Button>
    </template>

    <Alert v-if="missing.length" variant="warning" class="px-5 py-4">
      <CircleAlert />
      <AlertTitle>{{ t('prices.missing', missing.length) }}</AlertTitle>
      <AlertDescription>
        <ul class="mt-1 grid w-full gap-1">
          <li v-for="item in missing" :key="item.model">
            {{ t('prices.unknown', { model: item.model, turns: t('count.turns', { n: formats.integer(item.turns) }, item.turns), time: d(new Date(item.seen_at), 'time') }) }}
          </li>
        </ul>
        <p class="mt-2">{{ t('prices.hint') }}</p>
      </AlertDescription>
    </Alert>

    <Strip :items="metrics" />

    <Panel :title="t('prices.title')" flush>
      <DataTable :collection="table" name="prices" :columns="columns">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <RecomputeDialog v-model:open="recomputing" />
  </Page>
</template>
