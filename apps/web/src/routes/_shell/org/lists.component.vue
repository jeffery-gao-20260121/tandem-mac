<script setup lang="ts">
import type { Activity } from '@tandem/models/api'
import { midnight } from '@tandem/common'
import { columnHelper, DataTable, Meter, Page, Panel, Person } from '@tandem/components'
import { useAccess, useCollection, useFormats, useOptions, usePlaceholder } from '@tandem/composables'
import { GetOrgListParams } from '@tandem/models/api'
import { useGetOrgOverview } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { Emails, Status } from '../../../components'
import { useNames } from '../../../composables'
import { cohort } from '../../../utils'
import { Scope } from './-components'

const route = getRouteApi('/_shell/org/lists')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const kinds = useOptions('cohort', GetOrgListParams.shape.kind.options)

const allows = useAccess()
const list = useCollection({ ...cohort(search.value), params: () => cohort(search.value).params, exportable: () => allows({ permission: 'tandem.reports.export' }) })
const data = computed(() => list.pages[0])
const { data: overview } = useGetOrgOverview(() => ({ scope: search.value.scope || undefined, range: 'week' as const }), { query: { placeholderData: keepPreviousData } })
const seats = computed(() => overview.value?.funnel.seats ?? 0)

const placeholder = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => t('lists.empty'))

const open = (member: Activity) => go({ to: '/org/members/$member', params: { member: member.member }, search: { scope: search.value.scope } })


const column = columnHelper<Activity>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }, () => h('span', { class: 'truncate text-xs text-muted-foreground @3xl/table:hidden' }, unit(row.original.unit))),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true, from: '3xl' } }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => h(Badge, { variant: 'gray' }, () => t(`account.${getValue()}`)), enableSorting: false, meta: { from: '4xl', facet: (value: string) => t(`account.${value}`) } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('seen_at', {
    header: () => t('term.last'),
    cell: ({ getValue }) => {
      const value = getValue()
      return value ? d(new Date(value), 'time') : t('ago.never')
    },
    meta: { muted: true },
  }),
  column.accessor('plugin', {
    header: () => t(search.value.kind === 'idle' ? 'lists.binding' : 'term.plugin'),
    enableSorting: false,
    cell: ({ getValue }) =>
      search.value.kind === 'idle'
        ? h(Badge, { variant: getValue() === 'unbound' ? 'red' : 'gray', dot: true }, () => t(getValue() === 'unbound' ? 'status.unbound' : 'lists.unused'))
        : h(Status, { value: getValue() }),
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.lists')" :description="t('lists.description')">
    <template #filters>
      <Scope :model-value="search.scope || data?.scope || ''" @update:model-value="(scope) => update({ scope })" />
      <span v-if="data" class="text-xs text-muted-foreground tabular-nums">{{ t('lists.period', { from: d(midnight(data.range.from), 'day'), to: d(midnight(data.range.to), 'day') }) }}</span>
    </template>

    <Tabs :model-value="search.kind" class="gap-4" @update:model-value="(kind) => update({ kind: kind as GetOrgListParams['kind'] })">
      <TabsList class="grid h-auto w-full grid-cols-1 items-stretch gap-4 bg-transparent p-0 text-foreground sm:grid-cols-3">
        <TabsTrigger
          v-for="kind in kinds"
          :key="kind.value"
          :value="kind.value"
          class="h-auto flex-col items-start justify-start gap-1.5 rounded-xl border border-border bg-card px-4 pt-3.5 pb-3 text-left font-normal whitespace-normal shadow-none hover:border-primary/30 data-[state=active]:border-primary/60 data-[state=active]:bg-primary/4 data-[state=active]:shadow-none"
        >
          <span class="text-[13px] text-foreground/80">{{ kind.label }}</span>
          <Skeleton v-if="!data" class="h-6 w-12 bg-foreground/6" />
          <span v-else class="text-2xl leading-none font-semibold tracking-tight">{{ formats.integer(data.segments[kind.value]) }}</span>
          <span class="min-h-8 text-xs text-muted-foreground">{{ t(`lists.${kind.value}`) }}</span>
          <span class="mt-auto flex w-full items-center gap-2 pt-1 text-xs text-muted-foreground">
            {{ t('lists.share') }}
            <Meter :value="data && seats ? data.segments[kind.value] / seats : null" :label="t('lists.share')" :format="formats.ratio" class="flex-1" />
          </span>
        </TabsTrigger>
      </TabsList>
      <TabsContent :value="search.kind">
        <Panel :title="t(`cohort.${search.kind}`)" :description="t('lists.note')" flush>
          <DataTable
            :collection="list"
            :name="`org-lists-${search.kind}`"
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
      </TabsContent>
    </Tabs>
  </Page>
</template>
