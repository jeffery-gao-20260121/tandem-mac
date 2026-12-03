<script setup lang="ts">
import type { Bar } from '@tandem/components'
import type { Spending } from '@tandem/models/api'
import { FolderKanban, FolderX } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Bars, columnHelper, DataTable, Meter, Page, palette, Panel, Sparkline, Tag } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { useListOrgProjects } from '@tandem/queries/api'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Range } from '../../../components'
import { useNames } from '../../../composables'
import { Export, Scope } from './-components'

const route = getRouteApi('/_shell/org/projects')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const { data, isPending, error, isPlaceholderData } = useListOrgProjects(() => ({ scope: search.value.scope || undefined, range: search.value.range }), {
  query: { placeholderData: keepPreviousData },
})

const scope = computed(() => search.value.scope || data.value?.scope || '')
const rows = computed(() => data.value?.projects ?? [])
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
          h('span', { class: 'flex items-center gap-1.5 font-medium' }, [name(row.original), project?.archived_at ? h(Tag, () => t('lifecycle.archived')) : null]),
          project ? h('span', { class: 'truncate text-xs text-muted-foreground' }, [project.kind, project.unit ? unit(project.unit) : t('scope.organization')].filter(Boolean).join(' · ')) : null,
        ]),
      ])
    },
  }),
  column.accessor('users', { header: () => t('figure.users.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('budget', { header: () => t('term.budget'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end', class: 'max-xl:hidden' } }),
  column.accessor('spent', {
    header: () => t('term.spent'),
    cell: ({ row }) => {
      const { budget, spent } = row.original
      if (!budget || spent === null) return formats.currency(spent)
      return h('span', { class: 'flex items-center justify-end gap-2' }, [
        h(Meter, { value: spent / budget, over: over(row.original), label: t('term.spent'), format: () => formats.currency(spent), class: 'w-40' }),
        over(row.original) ? h(Tag, { tone: 'red' }, () => t('ui.over')) : null,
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
    meta: { align: 'end', class: 'max-lg:hidden' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.projects')" :description="t('spending.description')">
    <template #actions>
      <Export :params="{ view: 'projects', scope: search.scope || undefined, range: search.range }" />
    </template>

    <template #filters>
      <Scope :model-value="scope" @update:model-value="(next) => update({ scope: next })" />
      <Range :model-value="search.range" :span="data?.range" @update:model-value="(range) => update({ range })" />
    </template>

    <div class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
      <div class="grid gap-4 lg:grid-cols-2">
        <Panel :title="t('spending.costs')" :description="t('spending.ranking')" :loading="isPending" :message="message">
          <Bars :items="costs" :label="t('figure.cost.label')" :format="formats.currency" />
        </Panel>
        <Panel :title="t('spending.budgets')" :description="t('spending.month')" :loading="isPending" :message="budgets.length ? undefined : t('spending.unbudgeted')">
          <Bars :items="budgets" :label="t('term.spent')" :format="formats.ratio" />
        </Panel>
      </div>

      <Panel :title="t('spending.details')" :description="t('spending.note')" flush>
        <DataTable :columns="columns" :data="rows" :sortable="false" @open="open">
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>
    </div>
  </Page>
</template>
