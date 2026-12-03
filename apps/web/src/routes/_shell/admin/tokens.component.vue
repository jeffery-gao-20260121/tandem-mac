<script setup lang="ts">
import type { Bar } from '@tandem/components'
import type { Token } from '@tandem/models/api'
import { Search } from '@lucide/vue'
import { compare, outdated, recent } from '@tandem/common'
import { Bars, columnHelper, Confirm, DataTable, Metric, Page, Panel, Person } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { useGetMyConfig, useListAdminTokens, useRevokeAdminToken } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { Label } from '@tandem/shadcn/components/label'
import { Switch } from '@tandem/shadcn/components/switch'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { TokenState } from '../../../components'
import { useNames } from '../../../composables'

const route = getRouteApi('/_shell/admin/tokens')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()
const allows = useAccess()

const { data, isPending, error } = useListAdminTokens()
const { data: config } = useGetMyConfig()
const { mutate: revoke } = useRevokeAdminToken()

const tokens = computed(() => (data.value ?? []).filter((token) => search.value.revoked || !token.revoked_at))
const placeholder = usePlaceholder({ isPending, error }, () => t('tokens.empty'))

const valid = computed(() => (data.value ?? []).filter((token) => !token.revoked_at))
const reporting = computed(() => valid.value.filter((token) => token.seen_at && recent(token.seen_at)).length)
const waiting = computed(() => valid.value.filter((token) => !token.seen_at).length)
const summary = computed(() => [
  { label: t('tokens.valid'), value: formats.integer(valid.value.length), detail: t('tokens.recent', { recent: formats.integer(reporting.value), waiting: formats.integer(waiting.value) }) },
  { label: t('token.revoked'), value: formats.integer((data.value?.length ?? 0) - valid.value.length) },
])

function distribution(read: (token: Token) => string | null, minimum?: string): Bar[] {
  const counts = new Map<string, number>()
  for (const token of valid.value) {
    const version = read(token)
    if (version) counts.set(version, (counts.get(version) ?? 0) + 1)
  }
  return [...counts]
    .sort(([a], [b]) => compare(b, a))
    .map(([version, count]) => ({ label: version, value: count, detail: minimum && outdated(version, minimum) ? t('plugin.upgrade') : formats.ratio(count / (valid.value.length || 1)) }))
}
const versions = computed(() => [
  { key: 'plugin', title: t('tokens.plugins'), items: distribution((token) => token.plugin_version, config.value?.min_plugin_version) },
  { key: 'client', title: t('tokens.clients'), items: distribution((token) => token.client_version) },
])

const confirming = ref(false)
const target = ref<Token>()

function ask(token: Token) {
  target.value = token
  confirming.value = true
}

const time = (value: string | null) => (value ? d(new Date(value), 'time') : '—')

const column = columnHelper<Token>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.person'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
  column.accessor('hint', { header: () => t('term.token'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, `…${getValue()}`) }),
  column.accessor('created_at', { header: () => t('term.issued'), cell: ({ getValue }) => d(new Date(getValue()), 'date'), meta: { muted: true } }),
  column.accessor('seen_at', { header: () => t('term.seen'), cell: ({ getValue }) => time(getValue()) }),
  column.accessor('ip', { header: 'IP', cell: ({ getValue }) => getValue() ?? '—', meta: { muted: true } }),
  column.accessor('plugin_version', { header: () => t('term.version'), cell: ({ getValue }) => getValue() ?? '—' }),
  column.accessor('client_version', { header: 'Claude Code', cell: ({ getValue }) => getValue() ?? '—', meta: { muted: true } }),
  column.display({ id: 'status', header: () => t('term.status'), cell: ({ row }) => h(TokenState, { token: row.original }) }),
  column.display({
    id: 'revoke',
    cell: ({ row }) => (row.original.revoked_at || !allows({ permission: 'tandem.tokens.revoke' }) ? null : h(Button, { variant: 'outline', size: 'xs', onClick: () => ask(row.original) }, () => t('ui.revoke'))),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.tokens')" :description="t('tokens.note')">
    <template #actions>
      <InputGroup class="h-8 w-48">
        <InputGroupInput :model-value="search.query" class="text-[13px]" :placeholder="t('tokens.search')" :aria-label="t('tokens.search')" @update:model-value="(query: string | number) => update({ query: String(query) })" />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
      <div class="flex h-8 items-center gap-2 rounded-md border px-2.5">
        <Switch id="revoked" :model-value="search.revoked" @update:model-value="(revoked) => update({ revoked })" />
        <Label for="revoked" class="text-[13px] font-normal">{{ t('tokens.toggle') }}</Label>
      </div>
    </template>

    <div class="grid gap-4 lg:grid-cols-3">
      <div class="grid content-start gap-4">
        <Metric v-for="item in summary" :key="item.label" v-bind="item" />
      </div>
      <Panel v-for="item in versions" :key="item.key" :title="item.title" :description="t('tokens.distribution')" :loading="isPending" :message="item.items.length ? undefined : t('tokens.unreported')">
        <Bars :items="item.items" :label="t('tokens.count')" :format="formats.integer" />
      </Panel>
    </div>

    <Panel :title="t('tokens.list')" flush>
      <DataTable :columns="columns" :data="tokens" :search="search.query" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <Confirm v-model:open="confirming" :title="target ? t('tokens.revoke.title', { name: target.name, hint: target.hint }) : ''" :description="t('tokens.revoke.detail')" :action="t('ui.revoke')" @confirm="target && revoke({ id: target.id })" />
  </Page>
</template>
