<script setup lang="ts">
import type { Account, Path } from '@tandem/models'
import { Download, Search, Upload } from '@lucide/vue'
import { within } from '@tandem/common'
import { columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Scope } from '../../../components'
import { useNamespaces } from '../../../composables'
import { grants, scope } from '../../../utils'

interface Member {
  name: string
  color: string
  email: string
  namespace: Path
  manager: string
  zone: string
  account: Account
  active: boolean
}

const route = getRouteApi('/_shell/admin/people')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t } = useI18n()
const { name, trail } = useNamespaces()

const tones = { admin: 'orange', write: 'blue', read: 'gray' } as const

const members = computed(() =>
  ([
    { name: 'Chen Mo', color: 'var(--chart-1)', email: 'chen.mo@example.com', namespace: 'ops', manager: '—', zone: 'Asia/Shanghai', account: 'team', active: true },
    { name: 'Xu Ting', color: 'var(--chart-2)', email: 'xu.ting@example.com', namespace: 'product', manager: 'chen.mo', zone: 'Asia/Shanghai', account: 'team', active: true },
    { name: 'Zhou Min', color: 'var(--chart-3)', email: 'zhou.min@example.com', namespace: 'rd', manager: 'xu.ting', zone: 'Asia/Shanghai', account: 'team', active: true },
    { name: 'Wang Lei', color: 'var(--chart-2)', email: 'wang.lei@example.com', namespace: 'rd/platform', manager: 'zhou.min', zone: 'Asia/Shanghai', account: 'team', active: true },
    { name: 'Lin Xiao', color: 'var(--chart-1)', email: 'lin.xiao@example.com', namespace: 'rd/app', manager: 'zhou.min', zone: 'Asia/Shanghai', account: 'team', active: true },
    { name: 'Song Yu', color: 'var(--chart-4)', email: 'song.yu@example.com', namespace: 'product', manager: 'xu.ting', zone: 'Asia/Shanghai', account: 'api', active: true },
    { name: 'Deng Tao', color: 'var(--chart-5)', email: 'deng.tao@example.com', namespace: 'sales/global', manager: 'xu.ting', zone: 'America/Los_Angeles', account: 'team', active: true },
    { name: 'Qian Jin', color: 'var(--chart-5)', email: 'qian.jin@example.com', namespace: 'rd/platform', manager: 'wang.lei', zone: 'Asia/Shanghai', account: 'none', active: false },
  ] satisfies Member[]).filter((member) => within(member.namespace, scope(search.value.namespace))),
)

const held = (email: string) => grants.filter((grant) => grant.principal === `user:${email}`)

const column = columnHelper<Member>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.name'), cell: ({ row }) => h(Person, { name: row.original.name, color: row.original.color }) }),
  column.accessor('email', { header: () => t('term.email'), meta: { muted: true } }),
  column.accessor('namespace', {
    header: () => t('term.namespace'),
    cell: ({ getValue }) =>
      h('span', { class: 'flex flex-col' }, [h('span', trail(getValue())), h('span', { class: 'font-mono text-xs text-muted-foreground' }, getValue())]),
  }),
  column.accessor('manager', { header: () => t('term.manager'), meta: { muted: true } }),
  column.accessor('zone', { header: () => t('term.zone'), meta: { muted: true } }),
  column.display({
    id: 'grants',
    header: () => t('term.grants'),
    cell: ({ row }) =>
      h(
        'span',
        { class: 'flex flex-wrap gap-1' },
        held(row.original.email).map((grant) => h(Tag, { tone: tones[grant.role] }, () => `${t(`role.${grant.role}`)} · ${grant.prefix === '*' ? name('*') : grant.prefix}`)),
      ),
  }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => t(`account.${getValue()}`) }),
  column.accessor('active', {
    header: () => t('term.status'),
    cell: ({ getValue }) => h(Tag, { tone: getValue() ? 'green' : 'gray', dot: true }, () => (getValue() ? t('members.active') : t('members.inactive'))),
  }),
  column.display({ id: 'edit', cell: () => h(Button, { variant: 'outline', size: 'xs' }, () => t('ui.edit')) }),
])
</script>

<template>
  <Page :title="t('shell.pages.members')" :description="t('members.note')">
    <template #actions>
      <div class="relative">
        <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input :model-value="search.query" class="h-8 w-44 rounded-md pl-8 text-[13px] shadow-none" :placeholder="t('members.search')" :aria-label="t('members.search')" @update:model-value="(query) => update({ query: String(query) })" />
      </div>
      <Scope :model-value="search.namespace" @update:model-value="(namespace) => update({ namespace })" />
      <Button variant="outline" size="sm" class="font-normal">
        <Download class="text-muted-foreground" />
        {{ t('members.template') }}
      </Button>
      <Button size="sm">
        <Upload />
        {{ t('members.import') }}
      </Button>
    </template>

    <Panel :title="t('members.list')" flush>
      <DataTable :columns="columns" :data="members" :search="search.query" :sortable="false" />
    </Panel>
  </Page>
</template>
