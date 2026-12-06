<script setup lang="ts">
import type { Bar, Series } from '@tandem/components'
import type { Project, Spending } from '@tandem/models/api'
import { Plus } from '@lucide/vue'
import { Bars, Board, Chart, columnHelper, DataTable, Meter, Page, palette, Panel, Strip } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListProjectsQueryKey, getListProjectsUrl, listProjects, useListOrgProjects, useListProjects } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Tabs, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { midnight } from '@tandem/common'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCompare, useNames } from '../../../../composables'
import { ProjectDialog } from '../../../../components'
import { counted } from '../../../../utils'

const route = getRouteApi('/_shell/admin/projects/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const allows = useAccess()
const compare = useCompare()
const { unit } = useNames()

type Status = typeof search.value.status
const list = useCollection({
  fetch: listProjects,
  key: getListProjectsQueryKey,
  url: getListProjectsUrl,
  params: () => ({ status: search.value.status === 'all' ? undefined : [search.value.status] }),
  sort: [{ id: 'name', desc: false }],
})
const { data: catalog } = useListProjects(() => ({ status: ['active' as const], limit: 200 }))
const reports = computed(() => allows({ permission: 'tandem.reports.read' }))
const { data: spendings } = useListOrgProjects(() => ({ range: 'recent' as const, limit: 200 }), { query: { enabled: reports } })

const placeholder = usePlaceholder({ isPending: computed(() => list.pending), error: computed(() => list.error) }, () => t('projects.empty'))
const active = computed(() => catalog.value?.items ?? [])
const counts = computed<Record<Status, number>>(() => {
  const statuses = catalog.value?.facets.status ?? {}
  return { active: statuses.active ?? 0, archived: statuses.archived ?? 0, all: (statuses.active ?? 0) + (statuses.archived ?? 0) }
})
const budgeted = computed(() => active.value.filter((project) => project.budget))
const over = computed(() => budgeted.value.filter((project) => (project.spent ?? 0) > (project.budget ?? 0)))
const limits = computed(() => budgeted.value.reduce((sum, project) => sum + (project.budget ?? 0), 0))
const spent = computed(() => budgeted.value.reduce((sum, project) => sum + (project.spent ?? 0), 0))
const kinds = computed<Bar[]>(() =>
  Object.entries(catalog.value?.facets.kind ?? {})
    .sort((a, b) => b[1] - a[1])
    .map(([kind, count], index) => ({ label: kind || t('projects.plain'), value: count, color: palette[index % palette.length] })),
)

const sum = (values: number[]) => values.reduce((total, value) => total + value, 0)
const recent = (item: Spending) => sum(item.series.slice(-4))
const earlier = (item: Spending) => sum(item.series.slice(-8, -4))
const rows = computed(() => spendings.value?.items ?? [])
const loose = computed(() => rows.value.find((item) => !item.project))
const turns = computed(() => sum(rows.value.map((item) => item.turns)))

const metrics = computed(() => [
  {
    label: t('projects.total'),
    value: formats.integer(counts.value.active),
    detail: t('projects.archived', { n: formats.integer(counts.value.archived) }),
    parts: counted(kinds.value, formats.integer, t('ui.other')),
  },
  {
    label: t('projects.budgeted'),
    value: formats.integer(budgeted.value.length),
    ticks: { value: budgeted.value.length, total: counts.value.active, labels: [t('projects.with', { n: formats.integer(budgeted.value.length) }), t('projects.count', { n: formats.integer(counts.value.active) })] as [string, string], color: 'var(--chart-2)' },
    detail: t('projects.monthly', { amount: formats.currency(limits.value) }),
  },
  {
    label: t('projects.over'),
    value: formats.integer(over.value.length),
    hint: t('projects.month'),
    detail: over.value.length ? over.value.map((project) => project.name).join(t('ui.comma')) : t('projects.within'),
    quota: { value: spent.value, total: limits.value, labels: [t('projects.used', { amount: formats.currency(spent.value) }), t('projects.limit', { amount: formats.currency(limits.value) })] as [string, string], color: over.value.length ? 'var(--color-destructive)' : undefined },
  },
  ...(reports.value
    ? [
        {
          label: t('projects.loose'),
          value: turns.value ? formats.ratio((loose.value?.turns ?? 0) / turns.value) : '—',
          hint: t('projects.unattributed'),
          detail: t('projects.stray', { n: formats.integer(loose.value?.turns ?? 0) }),
          ticks: { value: loose.value?.turns ?? 0, total: turns.value, labels: [t('count.turns', { n: formats.integer(loose.value?.turns ?? 0) }, loose.value?.turns ?? 0), t('projects.turns', { n: formats.integer(turns.value) }, turns.value)] as [string, string], color: 'var(--chart-4)' },
        },
      ]
    : []),
])

const weeks = computed(() => spendings.value?.weeks ?? [])
const weekly = computed<Series[]>(() => [
  { key: 'attributed', label: t('projects.attributed'), color: palette[0], mark: 'bar', values: weeks.value.map((_, index) => sum(rows.value.filter((item) => item.project).map((item) => item.series[index] ?? 0))) },
  { key: 'unattributed', label: t('ui.unattributed'), color: 'var(--chart-muted)', mark: 'bar', values: weeks.value.map((_, index) => loose.value?.series[index] ?? 0) },
])
const ranking = computed<Bar[]>(() =>
  rows.value
    .filter((item) => item.cost > 0)
    .slice(0, 10)
    .map((item) => ({
      id: item.project?.slug,
      label: item.project?.name ?? t('ui.unattributed'),
      value: item.cost,
      detail: t('count.members', { n: formats.integer(item.users) }, item.users),
      change: compare(recent(item), earlier(item), { format: formats.currency, polarity: 0 }),
    })),
)
const total = computed(() => sum(rows.value.map((item) => item.cost)))
const height = computed(() => Math.min(220, Math.max(160, ranking.value.length * 42 + 20)))

const statuses = computed(() => (['active', 'archived', 'all'] as const).map((value) => ({ value, label: value === 'all' ? t('ui.all') : t(`lifecycle.${value}`) })))
const creating = ref(false)

const column = columnHelper<Project>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.project'),
    cell: ({ row }) => h('span', { class: 'flex flex-col' }, [h('span', { class: 'font-medium' }, row.original.name), h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.slug)]),
  }),
  column.accessor('kind', { header: () => t('term.kind'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true, facet: (value: string) => value || t('projects.plain') } }),
  column.accessor('unit', {
    header: () => t('term.owner'),
    cell: ({ getValue }) => {
      const path = getValue()
      return path === null ? h('span', { class: 'text-muted-foreground' }, t('scope.organization')) : h('span', { class: 'flex flex-col' }, [h('span', unit(path)), h('span', { class: 'font-mono text-xs text-muted-foreground' }, path)])
    },
  }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Badge, { variant: getValue() === 'active' ? 'green' : 'gray', dot: true }, () => t(`lifecycle.${getValue()}`)), enableSorting: false }),
  column.accessor('rules', { header: () => t('term.rules'), cell: ({ getValue }) => formats.integer(getValue().length), enableSorting: false, meta: { align: 'end' } }),
  column.accessor('budget', { header: () => t('term.budget'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('spent', {
    header: () => t('term.spent'),
    cell: ({ row }) => {
      const { budget, spent } = row.original
      if (!budget || spent === null) return formats.currency(spent)
      return h(Meter, { value: spent / budget, over: spent > budget, label: t('term.spent'), format: () => formats.currency(spent), class: 'ml-auto w-40' })
    },
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.projects')" :description="t('projects.description')">
    <template #actions>
      <Button v-if="allows({ permission: 'iam.projects.write' })" size="sm" @click="creating = true">
        <Plus />
        {{ t('projects.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Board v-if="reports && ranking.length" class="items-stretch" :class="{ 'lg:grid-cols-2': ranking.length > 2 }">
      <Panel v-if="ranking.length > 1" :title="t('projects.spread')" :description="t('projects.split')">
        <Bars :items="ranking" :label="t('figure.cost.label')" :format="formats.currency" />
        <template #footer>
          <span class="text-muted-foreground">{{ t('projects.sum', { n: formats.integer(rows.length) }) }}</span>
          <span class="ml-auto font-medium tabular-nums">{{ formats.currency(total) }}</span>
        </template>
      </Panel>
      <Panel :title="t('projects.weekly')" :description="t('projects.trend')">
        <Chart class="flex-1" :labels="weeks.map((week) => d(midnight(week), 'week'))" :titles="weeks.map((week) => t('ui.week', { date: d(midnight(week), 'day') }))" :series="weekly" :partial="true" :format="formats.currency" :tick="formats.dollars" :height="height" />
      </Panel>
    </Board>

    <Panel :title="t('projects.list')" :description="t('projects.note')" flush>
      <DataTable
        :collection="list"
        name="projects"
        :columns="columns"
        :on-open="(project) => go({ to: '/admin/projects/$project', params: { project: project.slug } })"
      >
        <template #filters>
          <Tabs :model-value="search.status" @update:model-value="(status) => update({ status: status as Status })">
            <TabsList class="h-8">
              <TabsTrigger v-for="option in statuses" :key="option.value" :value="option.value" class="px-2.5 text-xs">
                {{ option.label }}
                <Badge variant="count">{{ formats.integer(counts[option.value]) }}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <ProjectDialog v-model:open="creating" @saved="(project) => go({ to: '/admin/projects/$project', params: { project: project.slug } })" />
  </Page>
</template>
