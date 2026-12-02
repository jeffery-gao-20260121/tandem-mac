<script setup lang="ts">
import type { Status } from '@tandem/models'
import { Search } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel, Person } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { Label } from '@tandem/shadcn/components/label'
import { Switch } from '@tandem/shadcn/components/switch'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Health } from '../../../components'

interface Token {
  name: string
  color: string
  hint: string
  issued: string
  seen: string
  ip: string
  plugin: string
  client: string
  status: Status
}

const route = getRouteApi('/_shell/admin/tokens')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, d } = useI18n()

const tokens = computed<Token[]>(() =>
  ([
    { name: 'Lin Xiao', color: 'var(--chart-1)', hint: '…a3f2', issued: d(new Date('2026-10-21T09:00'), 'day'), seen: t('ago.minute', { n: 12 }), ip: '10.12.8.41', plugin: '0.1.1', client: '2.1.284', status: 'active' },
    { name: 'Wang Lei', color: 'var(--chart-2)', hint: '…9d07', issued: d(new Date('2026-11-27T10:31'), 'day'), seen: t('ago.minute', { n: 8 }), ip: '10.12.14.7', plugin: '0.1.1', client: '2.1.286', status: 'active' },
    { name: 'Zheng Nan', color: 'var(--chart-1)', hint: '…e51c', issued: d(new Date('2026-10-15T09:00'), 'day'), seen: t('ago.day', { n: 6 }), ip: '10.12.3.88', plugin: '0.1.0', client: '2.1.279', status: 'silent' },
    { name: 'Fang Zhou', color: 'var(--chart-3)', hint: '…40ab', issued: d(new Date('2026-10-18T09:00'), 'day'), seen: t('ago.day', { n: 5 }), ip: '10.12.22.19', plugin: '0.1.1', client: '2.1.281', status: 'silent' },
    { name: 'Qian Jin', color: 'var(--chart-5)', hint: '…c2f8', issued: d(new Date('2026-10-09T09:00'), 'day'), seen: d(new Date('2026-11-12T09:00'), 'day'), ip: '10.12.5.63', plugin: '0.1.0', client: '2.1.266', status: 'revoked' },
  ] satisfies Token[]).filter((token) => search.value.revoked || token.status !== 'revoked'),
)

const column = columnHelper<Token>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.person'), cell: ({ row }) => h(Person, { name: row.original.name, color: row.original.color }) }),
  column.accessor('hint', { header: () => t('term.token'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()) }),
  column.accessor('issued', { header: () => t('term.issued'), meta: { muted: true } }),
  column.accessor('seen', { header: () => t('term.seen') }),
  column.accessor('ip', { header: 'IP', meta: { muted: true } }),
  column.accessor('plugin', { header: () => t('term.version') }),
  column.accessor('client', { header: 'Claude Code' }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Health, { value: getValue() }) }),
  column.display({
    id: 'revoke',
    cell: ({ row }) => (row.original.status === 'revoked' ? null : h(Button, { variant: 'outline', size: 'xs' }, () => t('ui.revoke'))),
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.tokens')" :description="t('tokens.note')">
    <template #actions>
      <div class="relative">
        <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input :model-value="search.query" class="h-8 w-44 rounded-md pl-8 text-[13px] shadow-none" :placeholder="t('tokens.search')" :aria-label="t('tokens.search')" @update:model-value="(query) => update({ query: String(query) })" />
      </div>
      <div class="flex h-8 items-center gap-2 rounded-md border px-2.5">
        <Switch id="revoked" :model-value="search.revoked" @update:model-value="(revoked) => update({ revoked })" />
        <Label for="revoked" class="text-[13px] font-normal">{{ t('tokens.toggle') }}</Label>
      </div>
    </template>

    <Panel :title="t('tokens.list')" flush>
      <DataTable :columns="columns" :data="tokens" :search="search.query" :sortable="false" />
    </Panel>
  </Page>
</template>
