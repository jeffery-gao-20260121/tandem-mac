<script setup lang="ts">
import type { Bar } from '@tandem/components'
import type { Price } from '@tandem/models/api'
import { CircleAlert, Plus, RefreshCw } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Bars, Board, Breakdown, columnHelper, Confirm, DataTable, ends, Page, palette, Panel, Strip } from '@tandem/components'
import { useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import {
  getListSystemPricesQueryKey,
  getListSystemPricesUrl,
  listSystemPrices,
  useDeleteSystemPrice,
  useGetSystemOverview,
  useListSystemOrganizations,
  useListSystemPrices,
  useListUnpricedModels,
} from '@tandem/queries/api'
import { Alert, AlertDescription, AlertTitle } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCompare } from '../../../composables'
import { PriceDialog, RecomputeDialog } from './-components'

const { t, n, d } = useI18n()

const { data: catalog } = useListSystemPrices(() => ({ limit: 200 }))
const table = useCollection({ fetch: listSystemPrices, key: getListSystemPricesQueryKey, url: getListSystemPricesUrl, sort: [{ id: 'model', desc: false }] })
const { data: missing } = useListUnpricedModels(() => ({ limit: 200 }))
const unpriced = computed(() => missing.value?.items)
const { mutate: remove } = useDeleteSystemPrice()

const formats = useFormats()
const compare = useCompare()
const { data: overview } = useGetSystemOverview(() => ({ days: 30 as const }))
const { data: leaders } = useListSystemOrganizations(() => ({ days: 30 as const, sort: '-cost' as const, limit: 10 }))
const days = computed(() => overview.value?.days ?? [])
const metrics = computed(() => {
  const models = Object.entries(catalog.value?.facets.model ?? {}).sort((a, b) => b[1] - a[1])
  const missing = unpriced.value?.length ?? 0
  const cost = overview.value?.usage.cost ?? 0
  return [
    {
      label: t('prices.priced'),
      value: formats.integer(models.length),
      detail: t('prices.entries', { n: formats.integer(catalog.value?.total ?? 0) }),
      ticks: { value: models.length, total: models.length + missing, labels: [t('prices.done', { n: formats.integer(models.length) }), t('prices.seen', { n: formats.integer(models.length + missing) })] as [string, string] },
    },
    {
      label: t('prices.unpriced'),
      value: formats.integer(missing),
      hint: t('prices.zero'),
      detail: missing ? t('prices.zero') : t('prices.covered'),
      ticks: { value: missing, total: models.length + missing, labels: [t('prices.open', { n: formats.integer(missing) }), t('prices.seen', { n: formats.integer(models.length + missing) })] as [string, string], color: 'var(--chart-4)' },
    },
    {
      label: t('prices.cost'),
      value: formats.currency(cost),
      change: overview.value ? compare(cost, overview.value.previous.cost, { format: formats.currency, polarity: 0 }) : undefined,
      detail: t('prices.everyone'),
      trend: { series: { key: 'cost', label: t('figure.cost.label'), color: palette[0], mark: 'bar' as const, values: days.value.map((item) => item.cost) }, titles: days.value.map((item) => day(item.date)), labels: ends(days.value.map((item) => d(midnight(item.date), 'week'))), format: formats.currency },
    },
  ]
})
const totals = computed(() => {
  const usage = overview.value?.usage
  const organizations = overview.value?.organizations
  return [
    { label: t('platform.users.label'), value: formats.integer(usage?.users ?? 0) },
    { label: t('figure.turns.label'), value: formats.integer(usage?.turns ?? 0) },
    { label: t('prices.using'), value: `${formats.integer(ranking.value.length)} / ${formats.integer(organizations?.total ?? 0)}` },
    { label: t('figure.tokens.label'), value: formats.tokens(usage?.tokens ?? 0) },
    { label: t('figure.cost.label'), value: formats.currency(usage?.cost ?? 0) },
    { label: t('prices.before'), value: formats.currency(overview.value?.previous.cost ?? 0) },
  ]
})
const ranking = computed<Bar[]>(() =>
  (leaders.value?.items ?? [])
    .filter((item) => item.usage.cost > 0)
    .slice(0, 5)
    .map((item) => ({
      id: item.id,
      label: item.name,
      value: item.usage.cost,
      detail: t('count.members', { n: formats.integer(item.usage.users) }, item.usage.users),
      change: compare(item.usage.cost, item.previous.cost, { format: formats.currency, polarity: 0 }),
    })),
)
const mix = computed(() => (overview.value?.models ?? []).filter((model) => model.cost > 0).map((model, index) => ({ label: model.model, value: model.cost, color: palette[index % palette.length] })))

const placeholder = usePlaceholder({ isPending: computed(() => table.pending), error: computed(() => table.error) }, () => t('prices.empty'))

const editing = ref(false)
const recomputing = ref(false)
const confirming = ref(false)
const draft = ref<Partial<Price>>({})
const subject = ref<Price>()

const day = (value: string) => d(midnight(value), 'date')

function edit(price: Partial<Price>) {
  draft.value = price
  editing.value = true
}

function ask(price: Price) {
  subject.value = price
  confirming.value = true
}

const rate = (value: number) => n(value, 'currency')

const column = columnHelper<Price>()
const columns = column.columns([
  column.accessor('model', { header: () => t('term.model'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()), meta: { facet: (value: string) => value } }),
  column.accessor('effective', { header: () => t('term.effective'), cell: ({ getValue }) => day(getValue()), meta: { muted: true } }),
  column.accessor('input', { header: () => t('term.input'), cell: ({ getValue }) => rate(getValue()), enableSorting: false }),
  column.accessor('output', { header: () => t('term.output'), cell: ({ getValue }) => rate(getValue()), enableSorting: false }),
  column.accessor('cache_read', { header: () => t('term.read'), cell: ({ getValue }) => rate(getValue()), enableSorting: false }),
  column.accessor('cache_write_5m', { header: () => t('term.short'), cell: ({ getValue }) => rate(getValue()), enableSorting: false }),
  column.accessor('cache_write_1h', { header: () => t('term.long'), cell: ({ getValue }) => rate(getValue()), enableSorting: false, meta: { from: '3xl' } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1.5' }, [
        h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original) }, () => t('ui.edit')),
        h(Button, { variant: 'outline', size: 'xs', onClick: () => ask(row.original) }, () => t('ui.delete')),
      ]),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.system.prices')" :description="t('prices.note')">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="recomputing = true">
        <RefreshCw class="text-muted-foreground" />
        {{ t('prices.recompute') }}
      </Button>
      <Button size="sm" @click="edit({})">
        <Plus />
        {{ t('prices.add') }}
      </Button>
    </template>

    <Alert v-if="unpriced?.length" variant="warning" class="px-5 py-4">
      <CircleAlert />
      <AlertTitle>{{ t('prices.missing', unpriced.length) }}</AlertTitle>
      <AlertDescription>
        <ul class="mt-1 grid w-full gap-2">
          <li v-for="item in unpriced" :key="item.model" class="flex flex-wrap items-center gap-3">
            <span class="min-w-0 flex-1">{{ t('prices.unknown', { model: item.model, turns: t('count.turns', item.turns), time: d(new Date(item.seen_at), 'time') }) }}</span>
            <Button size="xs" @click="edit({ model: item.model })">
              {{ t('prices.fill') }}
            </Button>
          </li>
        </ul>
      </AlertDescription>
    </Alert>

    <Strip :items="metrics" />

    <Board class="items-stretch xl:grid-cols-2">
      <Panel :title="t('prices.mix')" :description="t('prices.share')" :message="mix.length ? undefined : t('prices.nothing')">
        <Breakdown :items="mix" :label="t('figure.cost.label')" :format="formats.currency" />
        <template v-if="overview" #footer>
          <span class="text-muted-foreground">{{ t('prices.models', { n: formats.integer(mix.length) }) }}</span>
          <span class="ml-auto font-medium tabular-nums">{{ formats.currency(overview.usage.cost) }}</span>
        </template>
      </Panel>
      <Panel :title="t('prices.organizations')" :description="t('prices.leading')" :message="ranking.length ? undefined : t('prices.nothing')">
        <Bars :items="ranking" :label="t('figure.cost.label')" :format="formats.currency" />
        <dl v-if="overview && ranking.length < 5" class="grid grid-cols-3 gap-3 rounded-lg bg-muted/50 px-4 py-3">
          <div v-for="item in totals" :key="item.label" class="flex min-w-0 flex-col gap-0.5">
            <dt class="truncate text-xs text-muted-foreground">{{ item.label }}</dt>
            <dd class="font-medium tabular-nums">{{ item.value }}</dd>
          </div>
        </dl>
        <template v-if="leaders" #footer>
          <span class="text-muted-foreground">{{ t('prices.spenders', { n: formats.integer(leaders.total) }) }}</span>
          <span class="ml-auto font-medium tabular-nums">{{ formats.currency(overview?.usage.cost ?? 0) }}</span>
        </template>
      </Panel>
    </Board>

    <Panel :title="t('prices.title')" flush lazy>
      <DataTable
        :collection="table"
        name="prices"
        :columns="columns"
      >
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <PriceDialog v-model:open="editing" :price="draft" />
    <RecomputeDialog v-model:open="recomputing" />

    <Confirm v-model:open="confirming" :title="subject ? t('prices.remove.title', { model: subject.model, date: day(subject.effective) }) : ''" :description="t('prices.remove.detail')" :action="t('ui.delete')" @confirm="subject && remove({ model: subject.model, effective: subject.effective })" />
  </Page>
</template>
