<script setup lang="ts">
import type { Bar } from '@tandem/components'
import type { Spending } from '@tandem/models/api'
import { FolderKanban, FolderX } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Bars, Breakdown, columnHelper, DataTable, ends, Meter, Page, palette, Panel, Sparkline, Strip, Summary } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { getListOrgProjectsUrl, useListOrgProjects } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Range } from '../../../components'
import { useNames } from '../../../composables'
import { Export, Scope, Unattributed } from './-components'

const route = getRouteApi('/_shell/org/projects')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const { data, isPending, error, isPlaceholderData } = useListOrgProjects(() => ({ scope: search.value.scope || undefined, range: search.value.range, limit: 200 }), {
  query: { placeholderData: keepPreviousData },
})

const scope = computed(() => search.value.scope || data.value?.scope || '')
const rows = computed(() => data.value?.items ?? [])
const unattributed = computed(() => rows.value.some((row) => !row.project))
const placeholder = usePlaceholder({ isPending, error }, () => t('spending.empty'))
const message = computed(() => (rows.value.length ? undefined : placeholder.value))
const titles = computed(() => (data.value?.weeks ?? []).map((week) => t('ui.week', { date: d(midnight(week), 'day') })))

const name = (row: Spending) => row.project?.name ?? t('ui.unattributed')
const over = (row: Spending) => row.over
const costs = computed<Bar[]>(() => rows.value.map((row) => ({ label: name(row), value: row.cost })))
const budgets = computed<Bar[]>(() =>
  rows.value
    .filter((row) => row.budget && row.spent !== null)
    .map((row) => ({
      label: name(row),
      value: (row.spent ?? 0) / (row.budget ?? 1),
      color: row.over ? 'var(--bad)' : undefined,
      detail: `${formats.currency(row.spent)} / ${formats.currency(row.budget)}`,
    }))
    .sort((a, b) => (b.value ?? 0) - (a.value ?? 0)),
)

const unbudgeted = computed(() => rows.value.filter((row) => row.project && !row.budget).map(name))
const sums = computed(() => {
  const budgeted = rows.value.filter((row) => row.budget && row.spent !== null)
  const budget = budgeted.reduce((sum, row) => sum + (row.budget ?? 0), 0)
  const spent = budgeted.reduce((sum, row) => sum + (row.spent ?? 0), 0)
  return {
    costs: [
      { label: t('spending.summary.total'), value: formats.currency(rows.value.reduce((sum, row) => sum + row.cost, 0)) },
      { label: t('spending.summary.projects'), value: formats.integer(rows.value.filter((row) => row.project).length) },
      { label: t('ui.unattributed'), value: formats.currency(rows.value.find((row) => !row.project)?.cost ?? 0) },
    ],
    budgets: [
      { label: t('spending.summary.budget'), value: formats.currency(budget) },
      { label: t('spending.summary.spent'), value: formats.currency(spent) },
      { label: t('spending.summary.left'), value: formats.currency(Math.max(0, budget - spent)) },
      { label: t('spending.summary.over'), value: formats.integer(budgeted.filter((row) => row.over).length) },
    ],
  }
})

const tiles = computed(() => {
  const named = rows.value.filter((row) => row.project)
  const budgeted = rows.value.filter((row) => row.budget && row.spent !== null)
  const budget = budgeted.reduce((sum, row) => sum + (row.budget ?? 0), 0)
  const spent = budgeted.reduce((sum, row) => sum + (row.spent ?? 0), 0)
  const over = budgeted.filter((row) => row.over).length
  const loose = rows.value.find((row) => !row.project)?.cost ?? 0
  const weeks = (rows.value[0]?.series ?? []).map((_value, index) => rows.value.reduce((sum, row) => sum + (row.series[index] ?? 0), 0))
  return [
    {
      label: t('spending.kpis.projects'),
      value: formats.integer(named.length),
      detail: t('spending.kpis.turns', { n: formats.integer(rows.value.reduce((sum, row) => sum + row.turns, 0)) }),
      ticks: { value: budgeted.length, total: named.length, color: palette[2], labels: [t('spending.scale.budgeted', { n: formats.integer(budgeted.length) }), t('spending.scale.projects', { n: formats.integer(named.length) })] as [string, string] },
    },
    {
      label: t('figure.cost.label'),
      hint: t('figure.cost.hint'),
      value: formats.currency(rows.value.reduce((sum, row) => sum + row.cost, 0)),
      detail: t('spending.kpis.unattributed', { value: formats.currency(loose) }),
      trend: { series: { key: 'cost', label: t('figure.cost.label'), color: palette[1], mark: 'bar' as const, values: weeks }, titles: titles.value, format: formats.currency, partial: true, labels: ends((data.value?.weeks ?? []).map((week) => d(midnight(week), 'week'))) },
    },
    {
      label: t('spending.kpis.usage.label'),
      hint: t('spending.kpis.usage.hint'),
      value: budget ? formats.ratio(spent / budget) : '—',
      detail: over ? t('spending.kpis.offenders', { names: budgeted.filter((row) => row.over).map(name).join(t('ui.comma')) }) : t('spending.kpis.within'),
      quota: { value: spent, total: budget, color: over ? 'var(--bad)' : palette[0], labels: [t('spending.scale.spent', { value: formats.currency(spent) }), t('spending.scale.budget', { value: formats.currency(budget) })] as [string, string] },
    },
  ]
})

function open(row: Spending) {
  const project = row.project?.slug ?? 'none'
  if (scope.value.startsWith('project:')) go({ to: '/org', search: { scope: scope.value, range: search.value.range } })
  else go({ to: '/org', search: { scope: search.value.scope, project, range: search.value.range } })
}

const column = columnHelper<Spending>()
const columns = column.columns([
  column.accessor((row) => name(row), {
    id: 'project',
    header: () => t('term.project'),
    cell: ({ row }) => {
      const project = row.original.project
      return h('span', { class: 'flex items-center gap-2.5' }, [
        h('span', { class: ['grid size-7 shrink-0 place-items-center rounded-md', project ? 'bg-primary/10 text-primary' : 'bg-muted text-muted-foreground'] }, [h(project ? FolderKanban : FolderX, { class: 'size-3.5' })]),
        h('span', { class: 'flex min-w-0 flex-col' }, [
          h('span', { class: 'flex items-center gap-1.5 font-medium' }, [name(row.original), project?.archived_at ? h(Badge, { variant: 'gray' }, () => t('lifecycle.archived')) : null]),
          project ? h('span', { class: 'truncate text-xs text-muted-foreground' }, [project.kind, project.unit ? unit(project.unit) : t('scope.organization')].filter(Boolean).join(' · ')) : null,
        ]),
      ])
    },
  }),
  column.accessor('users', { header: () => t('figure.users.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end', from: '3xl' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end', from: '4xl' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('budget', { header: () => t('term.budget'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end', from: '2xl' } }),
  column.accessor('spent', {
    header: () => t('term.spent'),
    cell: ({ row }) => {
      const { budget, spent } = row.original
      if (!budget || spent === null) return formats.currency(spent)
      return h('span', { class: 'flex items-center justify-end gap-2' }, [
        h(Meter, { value: spent / budget, over: over(row.original), label: t('term.spent'), format: () => formats.currency(spent), class: 'w-40' }),
        over(row.original) ? h(Badge, { variant: 'red' }, () => t('ui.over')) : null,
      ])
    },
    meta: { align: 'end' },
  }),
  column.accessor('series', {
    header: () => t('spending.trend'),
    cell: ({ getValue }) =>
      h(Sparkline, {
        class: 'ml-auto w-28',
        series: { key: 'cost', label: t('figure.cost.label'), color: palette[0], mark: 'line', values: getValue() },
        titles: titles.value,
        format: formats.currency,
        height: 28,
      }),
    meta: { align: 'end', from: '5xl' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.projects')" :description="t('spending.description')">
    <template #actions>
      <Export :url="getListOrgProjectsUrl({ scope: search.scope || undefined, range: search.range, format: 'csv' })" />
    </template>

    <template #filters>
      <Scope :model-value="scope" @update:model-value="(next) => update({ scope: next })" />
      <Range :model-value="search.range" :span="data?.range" @update:model-value="(range) => update({ range })" />
    </template>

    <div class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
      <Strip v-if="data" :items="tiles" />
      <Skeleton v-else class="h-24 rounded-xl bg-foreground/5" />

      <div class="grid gap-4">
        <Panel :title="t('spending.costs')" :description="t('spending.ranking')" :loading="isPending" :message="message">
          <Breakdown :items="costs" :label="t('figure.cost.label')" :format="formats.currency" />
          <template #footer>
            <Summary :items="sums.costs" />
          </template>
        </Panel>
        <Panel :title="t('spending.budgets')" :description="t('spending.month')" :loading="isPending" :message="budgets.length ? undefined : t('spending.unbudgeted')">
          <Bars :items="budgets" :label="t('term.spent')" :format="formats.ratio" :max="1" />
          <div v-if="unbudgeted.length" class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
            {{ t('spending.unset') }}
            <Badge v-for="item in unbudgeted" :key="item" variant="gray">
              {{ item }}
            </Badge>
          </div>
          <template v-if="budgets.length > 1" #footer>
            <Summary :items="sums.budgets" />
          </template>
        </Panel>
      </div>

      <Panel :title="t('spending.details')" :description="t('spending.note')" flush>
        <DataTable :columns="columns" :data="rows" :sortable="false" @open="open">
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>

      <Unattributed v-if="unattributed" :scope="search.scope || undefined" :range="search.range" />
    </div>
  </Page>
</template>
