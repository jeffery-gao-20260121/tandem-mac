<script setup lang="ts">
import type { Activity } from '@tandem/models/api'
import { Search } from '@lucide/vue'
import { columnHelper, DataTable, Page, palette, Panel, Person, Sparkline, Tag } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { useListOrgMembers } from '@tandem/queries/api'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Range, Status } from '../../../../components'
import { useDays, useNames } from '../../../../composables'
import { Export, Project, Scope } from '../-components'

const route = getRouteApi('/_shell/org/members/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const rescope = (scope: string) => update(scope.startsWith('project:') ? { scope, project: '' } : { scope })
const go = useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const { data, isPending, error } = useListOrgMembers(
  () => ({ scope: search.value.scope || undefined, project: search.value.project || undefined, range: search.value.range }),
  { query: { placeholderData: keepPreviousData } },
)

const scope = computed(() => search.value.scope || data.value?.scope || '')
const members = computed(() => data.value?.members ?? [])
const placeholder = usePlaceholder({ isPending, error }, () => t('usage.empty'))
const titles = useDays(() => data.value?.range)

const open = (member: Activity) => go({ to: '/org/members/$email', params: { email: member.email }, search: { scope: search.value.scope, range: search.value.range } })

const tags = (values: string[]) => h('span', { class: 'flex max-w-52 flex-wrap gap-1' }, values.map((value) => h(Tag, { key: value, tone: 'blue' }, () => value)))

const column = columnHelper<Activity>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Person, { name: row.original.name, detail: row.original.email }),
        row.original.status === 'inactive' ? h(Tag, () => t('membership.inactive')) : null,
      ]),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => h(Tag, () => t(`account.${getValue()}`)) }),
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
  }),
  column.accessor('active_days', { header: () => t('figure.active_days.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('sessions', { header: () => t('figure.sessions.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('turns', { header: () => t('figure.turns.label'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('figure.tokens.label'), cell: ({ getValue }) => formats.tokens(getValue()), meta: { align: 'end' } }),
  column.accessor('cost', { header: () => t('figure.cost.label'), cell: ({ getValue }) => formats.currency(getValue()), meta: { align: 'end' } }),
  column.accessor('skills', { header: () => t('term.skills'), enableSorting: false, cell: ({ getValue }) => tags(getValue()) }),
  column.accessor('connectors', { header: () => t('term.connectors'), enableSorting: false, cell: ({ getValue }) => tags(getValue()) }),
  column.accessor('seen_at', {
    header: () => t('term.last'),
    cell: ({ getValue }) => {
      const value = getValue()
      return value ? d(new Date(value), 'time') : t('ago.never')
    },
    meta: { muted: true },
  }),
  column.accessor('plugin', { header: () => t('term.plugin'), cell: ({ getValue }) => h(Status, { value: getValue() }) }),
])
</script>

<template>
  <Page :title="t('shell.pages.org.members')" :description="data ? t('usage.description', { n: formats.integer(members.length) }, members.length) : undefined">
    <template #actions>
      <Export :params="{ view: 'members', scope: search.scope || undefined, project: search.project || undefined, range: search.range }" />
    </template>

    <template #filters>
      <Scope :model-value="scope" @update:model-value="rescope" />
      <Project v-if="!scope.startsWith('project:')" :model-value="search.project" @update:model-value="(project) => update({ project })" />
      <Range :model-value="search.range" :span="data?.range" @update:model-value="(range) => update({ range })" />
      <InputGroup class="h-8 w-56 sm:ml-auto">
        <InputGroupInput :model-value="search.query" class="text-[13px]" :placeholder="t('usage.search')" :aria-label="t('usage.search')" @update:model-value="(query: string | number) => update({ query: String(query) })" />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
    </template>

    <Panel :title="t('usage.title')" :description="t('usage.note')" flush>
      <DataTable :columns="columns" :data="members" :search="search.query" :sort="[{ id: 'turns', desc: true }]" @open="open">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
