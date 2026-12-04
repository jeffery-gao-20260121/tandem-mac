<script setup lang="ts">
import type { Audit } from '@tandem/models/api'
import { CalendarDays } from '@lucide/vue'
import { Choice, columnHelper, DataTable, Panel, Person } from '@tandem/components'
import { useCollection, usePlaceholder } from '@tandem/composables'
import { getListAuditsQueryKey, getListAuditsUrl, getListSystemAuditsQueryKey, getListSystemAuditsUrl, listAudits, listSystemAudits } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { computed, h, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../composables'

type Days = 1 | 7 | 30 | 90

const props = withDefaults(defineProps<{ organization?: string; organizations?: Map<string, string> }>(), {
  organization: undefined,
  organizations: undefined,
})
const days = defineModel<Days>('days', { required: true })

const { t, n, d } = useI18n()
const { named } = useRegistry()

const order = [{ id: 'at', desc: true }]
const list = props.organizations
  ? useCollection({
      fetch: listSystemAudits,
      key: getListSystemAuditsQueryKey,
      url: getListSystemAuditsUrl,
      params: () => ({ days: days.value, organization: props.organization ? [props.organization] : undefined }),
      sort: order,
    })
  : useCollection({ fetch: listAudits, key: getListAuditsQueryKey, url: getListAuditsUrl, params: () => ({ days: days.value }), sort: order })

const placeholder = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => t('audit.empty'))
const periods = computed(() => [1, 7, 30, 90].map((value) => ({ value: String(value), label: t('ui.recent', { n: value }, value) })))
const description = computed(() =>
  list.total === undefined ? undefined : t('audit.total', { n: n(list.total, 'integer'), period: t('ui.recent', { n: days.value }, days.value) }, list.total),
)

const tones: Record<string, 'green' | 'blue' | 'red' | 'orange'> = {
  create: 'green',
  import: 'green',
  restore: 'green',
  redeem: 'green',
  enter: 'green',
  start: 'orange',
  switch: 'orange',
  update: 'blue',
  move: 'blue',
  reattribute: 'blue',
  export: 'blue',
  delete: 'red',
  revoke: 'red',
  archive: 'red',
  stop: 'red',
  reset: 'orange',
  read: 'orange',
  handle: 'orange',
}

function action(value: string) {
  const parts = value.split('.')
  if (parts.length < 3) return value
  const resource = parts.slice(1, -1).join('.')
  const operation = parts.at(-1) ?? value
  return `${named(`resource.${resource}`, resource)} · ${named(`action.${operation}`, operation)}`
}

const detail = (value: unknown) =>
  value && typeof value === 'object'
    ? Object.entries(value)
        .map(([key, item]) => `${key}: ${typeof item === 'object' && item !== null ? JSON.stringify(item) : String(item)}`)
        .join(' · ')
    : ''

const column = columnHelper<Audit>()
const columns = column.columns([
  column.accessor('at', { header: () => t('audit.at'), cell: ({ getValue }) => h('span', { class: 'whitespace-nowrap tabular-nums' }, d(new Date(getValue()), 'time')), meta: { muted: true } }),
  ...(props.organizations
    ? [
        column.accessor('organization', {
          header: () => t('audit.organization'),
          enableSorting: false,
          meta: { from: '4xl' },
          cell: ({ getValue }) => {
            const id = getValue()
            return id ? (props.organizations?.get(id) ?? id) : h(Badge, { variant: 'orange' }, () => t('audit.system'))
          },
        }),
      ]
    : []),
  column.accessor('actor', {
    header: () => t('audit.actor'),
    cell: ({ row }) => {
      const item = row.original
      const member = item.member_name ?? (item.details as { member?: unknown } | null)?.member
      if (item.actor.startsWith('user:')) return h(Person, { name: item.actor_name ?? item.actor, detail: item.actor_email ?? undefined })
      if (item.actor !== 'admin') return h('span', { class: 'font-medium' }, item.actor)
      return h('span', { class: 'flex flex-wrap items-center gap-1.5' }, [
        h('span', { class: 'font-medium', title: 'admin' }, t('audit.admin')),
        typeof member === 'string' ? h(Badge, { variant: 'orange', title: item.member_email ?? undefined }, () => t('audit.impersonating', { member })) : null,
      ])
    },
  }),
  column.accessor('action', {
    header: () => t('audit.action'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col items-start gap-1' }, [
        h(Badge, { variant: tones[row.original.action.split('.').at(-1) ?? ''] ?? 'gray', title: row.original.action }, () => action(row.original.action)),
        row.original.target_id ? h('span', { class: 'font-mono text-xs text-muted-foreground @3xl/table:hidden' }, row.original.target_id) : null,
      ]),
  }),
  column.accessor('target_type', {
    header: () => t('audit.target'),
    enableSorting: false,
    meta: { from: '3xl', facet: (value: string) => named(`object.${value}`, value) },
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col' }, [
        h('span', { class: 'font-mono text-xs' }, row.original.target_id ?? '—'),
        row.original.target_type ? h('span', { class: 'text-xs text-muted-foreground' }, named(`object.${row.original.target_type}`, row.original.target_type)) : null,
      ]),
  }),
  column.accessor('details', {
    header: () => t('audit.details'),
    enableSorting: false,
    cell: ({ getValue }) => h('span', { class: 'line-clamp-2 max-w-96 text-xs break-all' }, detail(getValue())),
    meta: { muted: true, from: '5xl' },
  }),
])
</script>

<template>
  <Panel :title="t('audit.title')" :description="description" flush>
    <DataTable
      :collection="list"
      :name="organizations ? 'system-audits' : 'audits'"
      :columns="columns"
    >
      <template #filters>
        <slot />
        <Choice :model-value="String(days)" :options="periods" :label="t('audit.period')" :icon="CalendarDays" @update:model-value="(value) => (days = Number(value) as Days)" />
      </template>
      <template #empty>
        {{ placeholder }}
      </template>
    </DataTable>
  </Panel>
</template>
