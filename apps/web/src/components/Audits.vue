<script setup lang="ts">
import type { Audit, AuditPage } from '@tandem/models/api'
import { CalendarDays, Search } from '@lucide/vue'
import { Choice, columnHelper, DataTable, Pager, pageSize, Panel, Tag } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { computed, h, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../composables'

interface Filters {
  actor: string
  action: string
  target: string
  days: 1 | 7 | 30 | 90
  page: number
}

const props = withDefaults(defineProps<{ result?: AuditPage; pending: boolean; error: unknown; filters: Filters; organizations?: Map<string, string> }>(), {
  result: undefined,
  organizations: undefined,
})

const emit = defineEmits<{ update: [patch: Partial<Filters>] }>()

const { t, n, d } = useI18n()
const { named } = useRegistry()

const placeholder = usePlaceholder({ isPending: toRef(props, 'pending'), error: toRef(props, 'error') }, () => t('audit.empty'))
const periods = computed(() => [1, 7, 30, 90].map((days) => ({ value: String(days), label: t('ui.recent', { n: days }, days) })))
const read = (event: Event) => (event.target as HTMLInputElement).value.trim()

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
          cell: ({ getValue }) => {
            const id = getValue()
            return id ? (props.organizations?.get(id) ?? id) : h(Tag, { tone: 'orange' }, () => t('audit.system'))
          },
        }),
      ]
    : []),
  column.accessor('actor', {
    header: () => t('audit.actor'),
    cell: ({ row }) => {
      const member = (row.original.details as { member?: unknown } | null)?.member
      if (row.original.actor !== 'admin') return h('span', { class: 'font-medium' }, row.original.actor)
      return h('span', { class: 'flex flex-wrap items-center gap-1.5' }, [
        h('span', { class: 'font-medium', title: 'admin' }, t('audit.admin')),
        typeof member === 'string' ? h(Tag, { tone: 'orange' }, () => t('audit.impersonating', { member })) : null,
      ])
    },
  }),
  column.accessor('action', {
    header: () => t('audit.action'),
    cell: ({ getValue }) => h(Tag, { tone: tones[getValue().split('.').at(-1) ?? ''] ?? 'gray', title: getValue() }, () => action(getValue())),
  }),
  column.accessor('target_id', {
    header: () => t('audit.target'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col' }, [
        h('span', { class: 'font-mono text-xs' }, row.original.target_id ?? '—'),
        row.original.target_type ? h('span', { class: 'text-xs text-muted-foreground' }, named(`object.${row.original.target_type}`, row.original.target_type)) : null,
      ]),
  }),
  column.accessor('details', { header: () => t('audit.details'), cell: ({ getValue }) => h('span', { class: 'line-clamp-2 max-w-96 text-xs break-all' }, detail(getValue())), meta: { muted: true } }),
])
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <slot />
    <InputGroup class="h-8 w-56">
      <InputGroupInput :model-value="filters.actor" class="text-[13px]" :placeholder="t('audit.placeholder.actor')" :aria-label="t('audit.actor')" @change="(event: Event) => emit('update', { actor: read(event) })" />
      <InputGroupAddon>
        <Search />
      </InputGroupAddon>
    </InputGroup>
    <InputGroup class="h-8 w-52">
      <InputGroupInput :model-value="filters.action" class="text-[13px]" :placeholder="t('audit.placeholder.action')" :aria-label="t('audit.action')" @change="(event: Event) => emit('update', { action: read(event) })" />
      <InputGroupAddon>
        <Search />
      </InputGroupAddon>
    </InputGroup>
    <InputGroup class="h-8 w-48">
      <InputGroupInput :model-value="filters.target" class="text-[13px]" :placeholder="t('audit.placeholder.target')" :aria-label="t('audit.target')" @change="(event: Event) => emit('update', { target: read(event) })" />
      <InputGroupAddon>
        <Search />
      </InputGroupAddon>
    </InputGroup>
    <Choice :model-value="String(filters.days)" :options="periods" :label="t('audit.period')" :icon="CalendarDays" @update:model-value="(days) => emit('update', { days: Number(days) as Filters['days'] })" />
  </div>

  <Panel :title="t('audit.title')" :description="result ? t('audit.total', { n: n(result.total, 'integer'), period: t('ui.recent', { n: filters.days }, filters.days) }, result.total) : undefined" flush>
    <DataTable :columns="columns" :data="result?.audits ?? []" :sortable="false">
      <template #empty>
        {{ placeholder }}
      </template>
    </DataTable>
    <Pager class="border-t" :page="filters.page" :total="result?.total ?? 0" :size="pageSize" @update:page="(page) => emit('update', { page })" />
  </Panel>
</template>
