<script setup lang="ts">
import type { Activity } from '@tandem/models/api'
import { ChartColumn, Ellipsis, VenetianMask } from '@lucide/vue'
import { columnHelper, DataTable, Page, palette, Panel, Person, Sparkline, Strip } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { useGetOrgOverview } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { Emails, Range, Status } from '../../../../components'
import { useDays, useFigures, useIdentity, useImpersonation, useNames } from '../../../../composables'
import { roster } from '../../../../utils'
import { Project, Scope } from '../-components'

const route = getRouteApi('/_shell/org/members/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const rescope = (scope: string) => update(scope.startsWith('project:') ? { scope, project: '' } : { scope })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { unit } = useNames()
const { me } = useIdentity()
const { impersonate } = useImpersonation()

const params = () => ({ scope: search.value.scope || undefined, project: search.value.project || undefined, range: search.value.range })
const list = useCollection({ ...roster(search.value), params: () => roster(search.value).params, exportable: () => allows({ permission: 'tandem.reports.export' }) })
const { data: overview } = useGetOrgOverview(params, { query: { placeholderData: keepPreviousData } })
const { tiles: figures, figure, trend } = useFigures(overview)

const first = computed(() => list.pages[0])
const scope = computed(() => search.value.scope || first.value?.scope || overview.value?.scope || '')
const placeholder = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => t('usage.empty'))
const titles = useDays(() => first.value?.range)

const tiles = computed(() => {
  const value = overview.value
  const { users, turns, cost } = figures.value
  const turned = figure('turns')
  const spent = figure('cost')
  if (!value || !users || !turns || !cost || !turned || !spent) return []
  const plugins = list.facets.plugin ?? {}
  const counted = Object.values(plugins).reduce((sum, count) => sum + count, 0)
  const normal = plugins.normal ?? 0
  const using = figure('users')?.value ?? 0
  const bars = trend(turned)
  return [
    {
      ...users,
      trend: undefined,
      detail: t('usage.users', { n: formats.integer(value.funnel.seats) }),
      quota: { value: using, total: value.funnel.seats, labels: [t('usage.scale.using', { n: formats.integer(using) }), t('usage.scale.all', { n: formats.integer(value.funnel.seats) })] as [string, string] },
    },
    { ...turns, detail: t('usage.average', { value: formats.decimal(using ? (turned.value ?? 0) / using : 0) }), trend: { ...bars, series: { ...bars.series, mark: 'bar' as const } } },
    { ...cost, detail: t('usage.average', { value: formats.currency(using ? (spent.value ?? 0) / using : 0) }), trend: trend(spent) },
    {
      label: t('usage.healthy.label'),
      hint: t('usage.healthy.hint'),
      value: formats.integer(normal),
      detail: t('usage.users', { n: formats.integer(counted) }),
      ticks: { value: normal, total: counted, labels: [t('usage.scale.normal', { n: formats.integer(normal) }), t('usage.scale.all', { n: formats.integer(counted) })] as [string, string] },
    },
  ]
})

const open = (member: Activity) => go({ to: '/org/members/$member', params: { member: member.member }, search: { scope: search.value.scope, range: search.value.range } })


const tags = (values: string[]) => h('span', { class: 'flex max-w-52 flex-wrap gap-1' }, values.map((value) => h(Badge, { key: value, variant: 'blue' }, () => value)))

const column = columnHelper<Activity>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Person, { name: row.original.name, detail: `${row.original.email} · ${unit(row.original.unit)}` }),
        row.original.status === 'inactive' ? h(Badge, { variant: 'gray' }, () => t('membership.inactive')) : null,
      ]),
  }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => h(Badge, { variant: 'gray' }, () => t(`account.${getValue()}`)), enableSorting: false, meta: { from: '6xl', facet: (value: string) => t(`account.${value}`) } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => t(`membership.${getValue()}`), enableSorting: false, meta: { hidden: true, facet: (value: string) => t(`membership.${value}`) } }),
  column.display({
    id: 'series',
    header: () => t('usage.daily'),
    cell: ({ row }) =>
      h(Sparkline, {
        class: 'w-28',
        series: { key: 'turns', label: t('figure.turns.label'), color: palette[0], mark: 'bar', values: row.original.series },
        titles: titles.value,
        format: formats.integer,
        height: 28,
      }),
    meta: { from: '4xl' },
  }),
  column.accessor('active_days', { header: () => t('figure.active_days.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end', from: '2xl' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end', from: '3xl' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('skills', { header: () => t('term.skills'), enableSorting: false, cell: ({ getValue }) => tags(getValue()), meta: { from: '6xl' } }),
  column.accessor('seen_at', {
    header: () => t('term.last'),
    cell: ({ getValue }) => {
      const value = getValue()
      return value ? d(new Date(value), 'time') : t('ago.never')
    },
    meta: { muted: true, from: '5xl' },
  }),
  column.accessor('plugin', { header: () => t('term.plugin'), cell: ({ getValue }) => h(Status, { value: getValue() }), enableSorting: false, meta: { facet: (value: string) => t(`status.${value}`) } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h(DropdownMenu, null, () => [
        h(DropdownMenuTrigger, { asChild: true }, () => h(Button, { 'variant': 'ghost', 'size': 'icon-xs', 'class': 'text-muted-foreground', 'aria-label': t('ui.actions'), 'onClick': (event: Event) => event.stopPropagation() }, () => h(Ellipsis))),
        h(DropdownMenuContent, { align: 'end' }, () => [
          h(DropdownMenuItem, { onSelect: () => open(row.original) }, () => [h(ChartColumn), t('usage.report')]),
          me.value?.admin && me.value.organization
            ? h(DropdownMenuItem, { disabled: row.original.status !== 'active' || row.original.member === me.value.member?.id, onSelect: () => me.value?.organization && impersonate({ organization: me.value.organization.id, member: row.original.member }) }, () => [h(VenetianMask), t('impersonation.view')])
            : null,
        ]),
      ]),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.members')" :description="list.total === undefined ? undefined : t('usage.description', { n: formats.integer(list.total) }, list.total)">

    <template #filters>
      <Scope :model-value="scope" @update:model-value="rescope" />
      <Project v-if="!scope.startsWith('project:')" :model-value="search.project" @update:model-value="(project) => update({ project })" />
      <Range :model-value="search.range" :span="first?.range" @update:model-value="(range) => update({ range })" />
    </template>

    <Strip v-if="tiles.length" :items="tiles" />
    <Skeleton v-else class="h-24 rounded-xl bg-foreground/5" />

    <Panel :title="t('usage.title')" :description="t('usage.note')" flush>
      <DataTable
        :collection="list"
        name="org-members"
        :columns="columns"
        selectable
        :identify="(member) => member.email"
        @open="open"
      >
        <template #empty>
          {{ placeholder }}
        </template>
        <template #bulk="{ selection, clear }">
          <Emails :selection="selection" @copied="clear" />
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
