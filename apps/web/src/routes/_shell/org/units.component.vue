<script setup lang="ts">
import type { Bar } from '@tandem/components'
import type { Branch } from '@tandem/models/api'
import { ChevronRight, Network, Users } from '@lucide/vue'
import { lineage, parse } from '@tandem/common'
import { Bars, columnHelper, DataTable, Page, Panel } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { getListOrgUnitsUrl, useListOrgUnits, useListReportScopes } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@tandem/shadcn/components/breadcrumb'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, Link, useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Range } from '../../../components'
import { useNames } from '../../../composables'
import { Export, Project, Scope } from './-components'

const route = getRouteApi('/_shell/org/units')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const rescope = (scope: string) => update(scope.startsWith('project:') ? { scope, project: '' } : { scope })
const go = useNavigate()

const { t } = useI18n()
const formats = useFormats()
const names = useNames()

const { data, isPending, error, isPlaceholderData } = useListOrgUnits(
  () => ({ scope: search.value.scope || undefined, project: search.value.project || undefined, range: search.value.range, limit: 200 }),
  { query: { placeholderData: keepPreviousData } },
)
const { data: choices } = useListReportScopes()

const scope = computed(() => search.value.scope || data.value?.scope || '')
const kind = computed(() => parse(scope.value).type)
const drillable = computed(() => kind.value === 'organization' || kind.value === 'unit')
const branches = computed(() => data.value?.items ?? [])
const placeholder = usePlaceholder({ isPending, error }, () => t('breakdown.empty'))
const message = computed(() => (branches.value.length ? undefined : placeholder.value))

const steps = computed(() => {
  const target = parse(scope.value)
  const known = new Set((choices.value?.units ?? []).map((item) => item.path))
  return [
    ...(choices.value?.organization && (target.type === 'organization' || target.type === 'unit') ? [{ scope: 'organization', label: t('scope.organization') }] : []),
    ...(target.type === 'unit' ? lineage(target.value).filter((path) => known.has(path)).map((path) => ({ scope: `unit:${path}`, label: names.unit(path) })) : []),
  ]
})

const label = (branch: Branch) => {
  if (branch.type === 'direct') return t('breakdown.direct')
  if (branch.type === 'unassigned') return t('ui.unassigned')
  return branch.name ?? names.unit(branch.unit)
}
const clickable = (branch: Branch) => drillable.value && branch.type === 'unit' && branch.unit !== null

const compare = (read: (branch: Branch) => number | null, detail: (branch: Branch) => string) =>
  [...branches.value].sort((a, b) => (read(b) ?? -1) - (read(a) ?? -1)).map((branch): Bar => ({ label: label(branch), value: read(branch), detail: detail(branch) }))
const users = (branch: Branch) => t('count.members', { n: formats.integer(branch.users) }, branch.users)
const comparisons = computed(() => [
  { key: 'active_rate', title: t('figure.active_rate.label'), description: t('breakdown.seated'), format: formats.ratio, items: compare((branch) => branch.active_rate, (branch) => t('breakdown.seats', { n: formats.integer(branch.seats) }, branch.seats)) },
  { key: 'turns_per_user', title: t('breakdown.average'), description: t('breakdown.intensity'), format: formats.decimal, items: compare((branch) => branch.turns_per_user, users) },
  { key: 'cost_per_user', title: t('figure.cost_per_user.label'), description: t('figure.cost_per_user.hint'), format: formats.currency, items: compare((branch) => branch.cost_per_user, users) },
])

function open(branch: Branch) {
  if (!clickable(branch) || !branch.unit) return
  if (branch.children) navigate({ search: (previous) => ({ ...previous, scope: `unit:${branch.unit}` }) })
  else go({ to: '/org/members', search: { scope: `unit:${branch.unit}`, project: search.value.project, range: search.value.range } })
}

const icon = (branch: Branch) => (branch.type === 'unit' ? Network : Users)

const column = columnHelper<Branch>()
const columns = column.columns([
  column.accessor('unit', {
    header: () => t('term.unit'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2 font-medium' }, [
        h('span', { class: 'grid size-6 place-items-center rounded-md bg-primary/10 text-primary' }, [h(icon(row.original), { class: 'size-3.5' })]),
        label(row.original),
        clickable(row.original) && row.original.children ? h(ChevronRight, { class: 'size-3.5 text-muted-foreground' }) : null,
      ]),
  }),
  column.accessor('members', { header: () => t('term.headcount'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end', from: '3xl' } }),
  column.accessor('users', { header: () => t('figure.users.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('active_rate', { header: () => t('figure.active_rate.label'), cell: ({ getValue }) => formats.ratio(getValue()), meta: { align: 'end' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('turns_per_user', { header: () => t('breakdown.average'), cell: ({ getValue }) => formats.decimal(getValue()), meta: { align: 'end', from: '4xl' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end', from: '4xl' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('cost_per_user', { header: () => t('figure.cost_per_user.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end', from: '5xl' } }),
  column.accessor('skills', {
    header: () => t('term.skills'),
    cell: ({ getValue }) => h('span', { class: 'flex flex-wrap gap-1' }, getValue().map((skill) => h(Badge, { key: skill, variant: 'blue' }, () => skill))),
    meta: { from: '6xl' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.units')" :description="data ? t('breakdown.description', { n: formats.integer(branches.length), scope: names.scope(scope) }, branches.length) : undefined">
    <template #actions>
      <Export :url="getListOrgUnitsUrl({ scope: search.scope || undefined, project: search.project || undefined, range: search.range, format: 'csv' })" />
    </template>

    <template #filters>
      <Scope :model-value="scope" @update:model-value="rescope" />
      <Project v-if="!scope.startsWith('project:')" :model-value="search.project" @update:model-value="(project) => update({ project })" />
      <Range :model-value="search.range" :span="data?.range" @update:model-value="(range) => update({ range })" />
    </template>

    <div v-if="steps.length" class="flex flex-wrap items-center justify-between gap-2">
      <Breadcrumb>
        <BreadcrumbList>
          <template v-for="(step, index) in steps" :key="step.scope">
            <BreadcrumbSeparator v-if="index" />
            <BreadcrumbItem>
              <BreadcrumbPage v-if="step.scope === scope" class="font-medium">
                {{ step.label }}
              </BreadcrumbPage>
              <BreadcrumbLink v-else as-child>
                <Link to="/org/units" :search="{ scope: step.scope, project: search.project, range: search.range }">
                  {{ step.label }}
                </Link>
              </BreadcrumbLink>
            </BreadcrumbItem>
          </template>
        </BreadcrumbList>
      </Breadcrumb>
      <span class="text-xs text-muted-foreground">{{ t('breakdown.drill') }}</span>
    </div>

    <div class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
      <div class="grid gap-4 lg:grid-cols-3">
        <Panel v-for="item in comparisons" :key="item.key" :title="item.title" :description="item.description" :loading="isPending" :message="message">
          <Bars :items="item.items" :label="item.title" :format="item.format" />
        </Panel>
      </div>

      <Panel :title="t('breakdown.details')" :description="t('breakdown.note')" flush>
        <DataTable :columns="columns" :data="branches" :sortable="false" @open="open">
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>
    </div>
  </Page>
</template>
