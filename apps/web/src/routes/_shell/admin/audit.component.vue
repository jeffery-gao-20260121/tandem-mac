<script setup lang="ts">
import { CalendarDays, ListFilter, Search } from '@lucide/vue'
import { Choice, columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { Action, Lookback } from '@tandem/models'
import { Input } from '@tandem/shadcn/components/input'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'

interface Entry {
  at: string
  actor: string
  color: string
  action: Action
  target: string
  detail: string
}

const route = getRouteApi('/_shell/admin/audit')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, d } = useI18n()

const tones = {
  namespace: 'blue',
  import: 'green',
  update: 'blue',
  grant: 'blue',
  issue: 'green',
  revoke: 'red',
  configure: 'orange',
  price: 'orange',
  recompute: 'orange',
  delete: 'red',
  view: 'orange',
  export: 'blue',
  job: 'gray',
} as const

const kinds = useOptions('action', Action.options)
const actions = computed(() => [{ value: 'all' as const, label: t('audit.all') }, ...kinds.value])
const periods = useOptions('period', Lookback.options)

const records = computed(() =>
  ([
    { at: d(new Date('2026-11-30T09:10'), 'time'), actor: t('audit.system'), color: 'var(--chart-4)', action: 'job', target: 'silence', detail: t('audit.listed', 2) },
    { at: d(new Date('2026-11-30T08:52'), 'time'), actor: 'Chen Mo', color: 'var(--chart-1)', action: 'view', target: 'Lin Xiao · 8f1c2a4e', detail: t('audit.viewed', 2) },
    { at: d(new Date('2026-11-29T16:42'), 'time'), actor: 'Zhou Min', color: 'var(--chart-2)', action: 'export', target: t('shell.pages.people'), detail: [t('range.week'), t('count.rows', 31)].join(' · ') },
    { at: d(new Date('2026-11-28T11:05'), 'time'), actor: 'Chen Mo', color: 'var(--chart-1)', action: 'configure', target: t('policy.content_upload.label'), detail: t('audit.switched') },
    { at: d(new Date('2026-11-28T10:20'), 'time'), actor: 'Chen Mo', color: 'var(--chart-1)', action: 'grant', target: 'rd', detail: t('audit.granted', { principal: 'user:zhou.min@example.com', role: t('role.admin') }) },
    { at: d(new Date('2026-11-27T15:20'), 'time'), actor: 'Chen Mo', color: 'var(--chart-1)', action: 'revoke', target: '…c2f8', detail: t('audit.deactivated', { name: 'Qian Jin' }) },
    { at: d(new Date('2026-11-27T15:18'), 'time'), actor: 'Chen Mo', color: 'var(--chart-1)', action: 'import', target: t('audit.merge'), detail: t('audit.merged', { added: 2, updated: 4, removed: 0 }) },
    { at: d(new Date('2026-11-27T10:31'), 'time'), actor: 'Wang Lei', color: 'var(--chart-2)', action: 'issue', target: '…9d07', detail: t('audit.exchanged') },
  ] satisfies Entry[]).filter((entry) => entry.actor.includes(search.value.actor) && (search.value.action === 'all' || entry.action === search.value.action)),
)

const column = columnHelper<Entry>()
const columns = column.columns([
  column.accessor('at', { header: () => t('term.at'), cell: ({ getValue }) => h('span', { class: 'tabular-nums' }, getValue()), meta: { muted: true } }),
  column.accessor('actor', { header: () => t('term.actor'), cell: ({ row }) => h(Person, { name: row.original.actor, color: row.original.color }) }),
  column.accessor('action', { header: () => t('term.action'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()] }, () => t(`action.${getValue()}`)) }),
  column.accessor('target', { header: () => t('term.target'), cell: ({ getValue }) => h('span', { class: 'font-medium' }, getValue()) }),
  column.accessor('detail', { header: () => t('term.detail'), meta: { muted: true } }),
])
</script>

<template>
  <Page :title="t('shell.pages.audit')" :description="t('audit.note')">
    <template #actions>
      <div class="relative">
        <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input :model-value="search.actor" class="h-8 w-40 rounded-md pl-8 text-[13px] shadow-none" :placeholder="t('term.actor')" :aria-label="t('term.actor')" @update:model-value="(actor) => update({ actor: String(actor) })" />
      </div>
      <Choice :model-value="search.action" :options="actions" :label="t('term.action')" :icon="ListFilter" @update:model-value="(action) => update({ action })" />
      <Choice :model-value="search.period" :options="periods" :label="t('term.period')" :icon="CalendarDays" @update:model-value="(period) => update({ period })" />
    </template>

    <Panel :title="t('audit.title')" flush>
      <DataTable :columns="columns" :data="records" :sortable="false" />
    </Panel>
  </Page>
</template>
