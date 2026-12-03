<script setup lang="ts">
import type { Activity } from '@tandem/models/api'
import { midnight } from '@tandem/common'
import { columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { useFormats, useOptions, usePlaceholder } from '@tandem/composables'
import { GetOrgListParams } from '@tandem/models/api'
import { useGetOrgList } from '@tandem/queries/api'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@tandem/shadcn/components/tabs'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Status } from '../../../components'
import { useNames } from '../../../composables'
import { Export, Scope } from './-components'

const route = getRouteApi('/_shell/org/lists')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const kinds = useOptions('cohort', GetOrgListParams.shape.kind.options)

const { data, isPending, error } = useGetOrgList(() => ({ scope: search.value.scope || undefined, kind: search.value.kind }), { query: { placeholderData: keepPreviousData } })

const placeholder = usePlaceholder({ isPending, error }, () => t('lists.empty'))

const open = (member: Activity) => go({ to: '/org/members/$email', params: { email: member.email }, search: { scope: search.value.scope } })

const column = columnHelper<Activity>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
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
    cell: ({ getValue }) =>
      search.value.kind === 'idle'
        ? h(Tag, { tone: getValue() === 'unbound' ? 'red' : 'gray', dot: true }, () => t(getValue() === 'unbound' ? 'status.unbound' : 'lists.unused'))
        : h(Status, { value: getValue() }),
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.lists')" :description="t('lists.description')">
    <template #actions>
      <Export :params="{ view: 'lists', kind: search.kind, scope: search.scope || undefined }" />
    </template>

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
          <span class="text-xs text-muted-foreground">{{ t(`lists.${kind.value}`) }}</span>
        </TabsTrigger>
      </TabsList>
      <TabsContent :value="search.kind">
        <Panel :title="t(`cohort.${search.kind}`)" :description="t('lists.note')" flush>
          <DataTable :columns="columns" :data="data?.members ?? []" :sortable="false" @open="open">
            <template #empty>
              {{ placeholder }}
            </template>
          </DataTable>
        </Panel>
      </TabsContent>
    </Tabs>
  </Page>
</template>
