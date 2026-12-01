<script setup lang="ts">
import type { Account, Path, Status } from '@tandem/models'
import { Download, Search } from '@lucide/vue'
import { within } from '@tandem/common'
import { columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { compact } from '@tandem/i18n'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import Health from '../../../../components/Health.vue'
import Range from '../../../../components/Range.vue'
import Scope from '../../../../components/Scope.vue'
import { scope, useNamespaces } from '../../../../namespaces'

interface Member {
  name: string
  email: string
  color: string
  namespace: Path
  account: Account
  days: number
  sessions: number
  turns: number
  tokens: number
  cost: number
  skills: string[]
  connectors: string[]
  last: string
  status: Status
}

const route = getRouteApi('/_shell/org/people/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, n } = useI18n()

const { trail } = useNamespaces()

const members = computed<Member[]>(() =>
  ([
    { name: '王磊', email: 'wang.lei', color: 'var(--chart-2)', namespace: 'rd/platform', account: 'team', days: 5, sessions: 21, turns: 642, tokens: 11200000, cost: 96.4, skills: ['code-review', 'test-writer', 'tandem-find'], connectors: ['github', 'jira'], last: t('ago.minute', { n: 8 }), status: 'active' },
    { name: '叶青', email: 'ye.qing', color: 'var(--chart-3)', namespace: 'ops', account: 'team', days: 5, sessions: 18, turns: 588, tokens: 9800000, cost: 84.1, skills: ['sql-helper', 'code-review'], connectors: ['sentry', 'github', 'slack'], last: t('ago.minute', { n: 25 }), status: 'active' },
    { name: '林晓', email: 'lin.xiao', color: 'var(--chart-1)', namespace: 'rd/app', account: 'team', days: 4, sessions: 12, turns: 412, tokens: 7100000, cost: 41.2, skills: ['code-review', 'test-writer', 'tandem-find'], connectors: ['github', 'clickup', 'notion'], last: t('ago.hour', { n: 2 }), status: 'active' },
    { name: '宋雨', email: 'song.yu', color: 'var(--chart-4)', namespace: 'product', account: 'api', days: 4, sessions: 9, turns: 236, tokens: 3900000, cost: 28.7, skills: ['docx', 'frontend-design'], connectors: ['notion', 'figma'], last: t('ago.yesterday'), status: 'active' },
    { name: '韩梅', email: 'han.mei', color: 'var(--chart-5)', namespace: 'success', account: 'team', days: 3, sessions: 6, turns: 118, tokens: 1800000, cost: 12.3, skills: ['xlsx'], connectors: ['microsoft365'], last: t('ago.day', { n: 2 }), status: 'active' },
    { name: '郑楠', email: 'zheng.nan', color: 'var(--chart-1)', namespace: 'rd/platform', account: 'team', days: 0, sessions: 0, turns: 0, tokens: 0, cost: 0, skills: [], connectors: [], last: t('ago.day', { n: 6 }), status: 'silent' },
    { name: '梁晨', email: 'liang.chen', color: 'var(--chart-3)', namespace: 'product', account: 'team', days: 0, sessions: 0, turns: 0, tokens: 0, cost: 0, skills: [], connectors: [], last: t('ago.day', { n: 14 }), status: 'idle' },
    { name: '何静', email: 'he.jing', color: 'var(--chart-4)', namespace: 'rd/app', account: 'team', days: 0, sessions: 0, turns: 0, tokens: 0, cost: 0, skills: [], connectors: [], last: t('ago.never'), status: 'missing' },
  ] satisfies Member[]).filter((member) => within(member.namespace, scope(search.value.namespace))),
)

const tags = (values: string[]) => h('span', { class: 'flex max-w-52 flex-wrap gap-1' }, values.map((value) => h(Tag, { tone: 'blue' }, () => value)))

const column = columnHelper<Member>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    enableSorting: false,
    cell: ({ row }) =>
      h(Link, { to: '/org/people/$email', params: { email: row.original.email }, class: 'hover:underline' }, () =>
        h(Person, { name: row.original.name, color: row.original.color }),
      ),
  }),
  column.accessor('namespace', { header: () => t('term.namespace'), enableSorting: false, cell: ({ getValue }) => trail(getValue()), meta: { muted: true } }),
  column.accessor('account', { header: () => t('term.account'), enableSorting: false, cell: ({ getValue }) => h(Tag, () => t(`account.${getValue()}`)) }),
  column.accessor('days', { header: () => t('term.days'), meta: { align: 'end' } }),
  column.accessor('sessions', { header: () => t('term.sessions'), meta: { align: 'end' } }),
  column.accessor('turns', { header: () => t('term.turns'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('term.tokens'), cell: ({ getValue }) => compact(getValue()), meta: { align: 'end' } }),
  column.accessor('cost', { header: () => t('term.cost'), cell: ({ getValue }) => n(getValue(), 'currency'), meta: { align: 'end' } }),
  column.accessor('skills', { header: () => t('term.skills'), enableSorting: false, cell: ({ getValue }) => tags(getValue()) }),
  column.accessor('connectors', { header: () => t('term.connectors'), enableSorting: false, cell: ({ getValue }) => tags(getValue()) }),
  column.accessor('last', { header: () => t('term.last'), enableSorting: false, meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.plugin'), enableSorting: false, cell: ({ getValue }) => h(Health, { value: getValue() }) }),
])
</script>

<template>
  <Page :title="t('shell.pages.people')" :description="t('people.description', { n: n(31, 'integer') })">
    <template #actions>
      <div class="relative">
        <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input :model-value="search.query" class="h-8 w-44 rounded-md pl-8 text-[13px] shadow-none" :placeholder="t('people.search')" :aria-label="t('people.search')" @update:model-value="(query) => update({ query: String(query) })" />
      </div>
      <Range :model-value="search.range" @update:model-value="(range) => update({ range })" />
      <Scope :model-value="search.namespace" @update:model-value="(namespace) => update({ namespace })" />
      <Button size="sm">
        <Download />
        {{ t('ui.export') }}
      </Button>
    </template>

    <Panel :title="t('people.usage')" flush>
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('people.note') }}</span>
      </template>
      <DataTable :columns="columns" :data="members" :search="search.query" :sort="[{ id: 'turns', desc: true }]" />
    </Panel>
  </Page>
</template>
