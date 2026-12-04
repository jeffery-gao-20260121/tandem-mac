<script setup lang="ts">
import type { Nested } from '@tandem/common'
import type { Unit } from '@tandem/models/api'
import type { Operation, Rollup } from './-components'
import { Building2, Network, Plus, Search } from '@lucide/vue'
import { leaf, nest, prune, scopes, within } from '@tandem/common'
import { Avatars, Meter, Page, palette, Panel, Sparkline, Strip, Tree } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { getListOrgMembersQueryOptions, useGetMe, useListBindings, useListMembers, useListSettings, useListUnits } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { useQueries } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDays, useRegistry } from '../../../../composables'
import { Actions, Operations, rollup } from './-components'
import { counted } from '../../../../utils'

interface Row extends Partial<Rollup> {
  key: string
  path: string | null
  name: string
  kind: string
  members: number | null
  bindings: number | null
  settings: Array<[string, unknown]>
  unit?: Unit
  children?: Row[]
}

const route = getRouteApi('/_shell/admin/units/')
const search = route.useSearch()
const navigate = route.useNavigate()
const go = useNavigate()

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { setting, value } = useRegistry()

const { data: me } = useGetMe()
const { data: units, isPending, error } = useListUnits()
const { data: roster } = useListMembers(() => ({ status: ['active' as const], limit: 1 }), { query: { enabled: computed(() => allows({ permission: 'iam.members.read' })) } })

const organization = computed(() => allows({ permission: 'iam.units.read', anchors: ['organization'] }))
const { data: settings } = useListSettings({ node: 'organization' }, { query: { enabled: computed(() => organization.value && allows({ permission: 'iam.settings.read', anchors: ['organization'] })) } })
const { data: bindings } = useListBindings({ node: 'organization', relation: ['own'], limit: 1 }, { query: { enabled: computed(() => organization.value && allows({ permission: 'iam.bindings.read', anchors: ['organization'] })) } })

const roots = computed(() => {
  const held = scopes(me.value?.permissions ?? [], 'tandem.reports.read')
  if (held.includes('organization')) return ['organization']
  const paths = held.filter((scope) => scope.startsWith('unit:')).map((scope) => scope.slice(5))
  return paths.filter((path) => !paths.some((other) => other !== path && within(path, other))).map((path) => `unit:${path}`)
})
const activity = useQueries({
  queries: () => roots.value.map((scope) => getListOrgMembersQueryOptions({ scope, range: 'recent', limit: 200 })),
  combine: (results) => ({
    members: results.flatMap((result) => result.data?.items ?? []),
    range: results.find((result) => result.data)?.data?.range,
    pending: results.some((result) => result.isPending),
    ready: results.length > 0,
  }),
})

const titles = useDays(() => activity.value.range)
const placeholder = usePlaceholder({ isPending, error }, () => t('ui.empty'))
const operation = ref<Operation>()

const tree = computed<Row[]>(() => {
  const list = units.value ?? []
  const usage = (path: string | null) => (activity.value.ready ? rollup(activity.value.members, path) : {})
  const convert = (nodes: Nested<Unit>[]): Row[] =>
    nodes.map((node) => ({
      key: node.path,
      path: node.path,
      name: node.name,
      kind: node.kind,
      members: list.filter((item) => within(item.path, node.path)).reduce((sum, item) => sum + item.members, 0),
      bindings: node.bindings,
      settings: Object.entries(node.settings),
      unit: node,
      children: node.children ? convert(node.children) : undefined,
      ...usage(node.path),
    }))
  const tops = convert(nest(list, (a, b) => a.name.localeCompare(b.name)))
  if (!organization.value) return tops
  return [
    {
      key: '*',
      path: null,
      name: me.value?.organization?.name ?? t('scope.organization'),
      kind: '',
      members: null,
      bindings: bindings.value ? bindings.value.total : null,
      settings: (settings.value ?? []).filter((item) => item.origin === 'organization').map((item) => [item.key, item.value] as [string, unknown]),
      children: tops.length ? tops : undefined,
      ...usage(null),
    },
  ]
})

const rows = computed(() => {
  const query = search.value.query.trim().toLowerCase()
  return query ? prune(tree.value, (row) => row.name.toLowerCase().includes(query) || (row.path ?? '').includes(query)) : tree.value
})

const metrics = computed(() => {
  const list = units.value ?? []
  const total = (path: string) => list.filter((item) => within(item.path, path)).reduce((sum, item) => sum + item.members, 0)
  const whole = activity.value.ready && activity.value.members.length ? rollup(activity.value.members, null) : undefined
  const vacant = list.filter((item) => !total(item.path)).length
  const placed = list.reduce((sum, item) => sum + item.members, 0)
  const depths = new Map<number, number>()
  for (const item of list) depths.set(item.path.split('/').length, (depths.get(item.path.split('/').length) ?? 0) + 1)
  const levels = [...depths].sort((a, b) => a[0] - b[0]).map(([depth, count], index) => ({ label: t('units.level', { n: depth }), value: count, color: palette[index % palette.length] }))
  const active = roster.value?.total ?? 0
  return [
    { label: t('units.total'), value: formats.integer(list.length), parts: counted(levels, formats.integer), detail: list.length ? t('units.depth', { n: Math.max(...list.map((item) => item.path.split('/').length)) }) : t('units.empty') },
    {
      label: t('units.assigned'),
      value: formats.integer(placed),
      hint: t('units.placed'),
      detail: t('units.placed'),
      ticks: { value: placed, total: active, labels: [t('units.inside', { n: formats.integer(placed) }), t('units.of', { n: formats.integer(active) })] as [string, string], color: 'var(--chart-2)' },
    },
    ...(whole
      ? [
          {
            label: t('units.using'),
            value: formats.integer(whole.users),
            hint: t('units.week'),
            detail: t('units.week'),
            ticks: { value: whole.users, total: placed, labels: [t('count.members', { n: formats.integer(whole.users) }, whole.users), t('ui.everyone', { n: formats.integer(placed) })] as [string, string] },
          },
        ]
      : []),
    {
      label: t('units.vacant'),
      value: formats.integer(vacant),
      hint: t('units.unused'),
      detail: vacant ? t('units.unused') : t('units.filled'),
      ticks: { value: list.length - vacant, total: list.length, labels: [t('units.staffed', { n: formats.integer(list.length - vacant) }), t('units.all', { n: formats.integer(list.length) })] as [string, string] },
    },
  ]
})

const empty = computed(() => !!units.value && !units.value.length)
const layout = 'grid-cols-[minmax(14rem,1fr)_7rem_9rem_5rem_3.5rem] @3xl/units:grid-cols-[minmax(17rem,1fr)_12rem_9rem_5rem_3.5rem] @5xl/units:grid-cols-[minmax(17rem,1fr)_12rem_6rem_9rem_8rem_5rem_3.5rem]'
const detail = (row: Row) => (row.path === null ? t('units.root') : row.name === leaf(row.path) ? undefined : row.path)
const count = (row: Row) => row.names?.length ?? row.members

const open = (row: Row) => go({ to: '/admin/units/$', params: { _splat: row.path ?? '*' } })
</script>

<template>
  <Page :title="t('shell.pages.admin.units')" :description="units ? t('units.description', { n: formats.integer(units.length) }, units.length) : undefined">
    <template #actions>
      <InputGroup class="h-8 w-56">
        <InputGroupInput
          :model-value="search.query"
          class="text-[13px]"
          :placeholder="t('units.search')"
          :aria-label="t('units.search')"
          @update:model-value="(query: string | number) => navigate({ search: { query: String(query) }, replace: true })"
        />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
      <Button v-if="allows({ permission: 'iam.units.write' })" size="sm" @click="operation = { kind: 'create', parent: '' }">
        <Plus />
        {{ t('units.create') }}
      </Button>
    </template>

    <Strip v-if="units?.length" :items="metrics" />

    <Panel :title="t('units.tree')" :description="t('units.week')" flush>
      <Empty v-if="empty && !organization">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Network />
          </EmptyMedia>
          <EmptyTitle>{{ t('units.empty') }}</EmptyTitle>
          <EmptyDescription>{{ t('units.start') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
      <Tree v-else class="@container/units" :items="rows" :identify="(row) => row.key" :label="t('units.tree')" :layout="layout" @open="open">
        <template #header>
          <span>{{ t('term.unit') }}</span>
          <span>{{ t('term.members') }}</span>
          <span class="text-right @max-5xl/units:hidden">{{ t('figure.users.label') }}</span>
          <span class="text-right">{{ t('figure.active_rate.label') }}</span>
          <span class="text-right @max-5xl/units:hidden">{{ t('units.trend') }}</span>
          <span class="text-right">{{ t('term.bindings') }}</span>
          <span />
        </template>
        <template #item="{ item }">
          <span class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 py-2">
            <span class="flex min-w-0 items-center gap-2.5">
              <span class="grid size-7 shrink-0 place-items-center rounded-md bg-primary/10 text-primary" aria-hidden="true">
                <component :is="item.path === null ? Building2 : Network" class="size-3.5" />
              </span>
              <span class="flex min-w-0 flex-col">
                <span class="truncate font-medium">{{ item.name }}</span>
                <span v-if="detail(item)" class="truncate text-xs text-muted-foreground" :class="{ 'font-mono': item.path !== null }">{{ detail(item) }}</span>
              </span>
            </span>
            <Badge variant="gray" v-if="item.kind">
              {{ item.kind }}
            </Badge>
            <Badge v-for="[key, raw] in item.settings" :key="key" variant="orange">
              {{ setting(key) }} · {{ value(key, raw) }}
            </Badge>
          </span>
        </template>
        <template #default="{ item }">
          <span class="flex min-w-0 items-center gap-2">
            <Skeleton v-if="activity.pending" class="h-4 w-20 bg-foreground/6" />
            <template v-else>
              <Avatars v-if="item.names?.length" class="@max-3xl/units:hidden" :names="item.names" />
              <span class="whitespace-nowrap tabular-nums" :class="{ 'text-muted-foreground': !count(item) }">
                {{ count(item) === null ? '—' : t('count.members', { n: formats.integer(count(item)) }, count(item) ?? 0) }}
              </span>
            </template>
          </span>
          <span class="text-right tabular-nums @max-5xl/units:hidden">{{ item.users === undefined ? '—' : formats.integer(item.users) }}</span>
          <span class="flex justify-end">
            <Meter v-if="item.rate !== undefined" :value="item.rate" :label="t('figure.active_rate.label')" :format="formats.ratio" />
            <span v-else class="text-muted-foreground">—</span>
          </span>
          <span class="flex justify-end @max-5xl/units:hidden">
            <Sparkline
              v-if="item.series?.some(Boolean)"
              class="w-28"
              :series="{ key: 'turns', label: t('figure.turns.label'), color: palette[0], mark: 'bar', values: item.series }"
              :titles="titles"
              :format="formats.integer"
              :height="24"
            />
            <span v-else class="text-muted-foreground">—</span>
          </span>
          <span class="text-right tabular-nums" :class="{ 'text-muted-foreground': !item.bindings }">{{ item.bindings ? formats.integer(item.bindings) : '—' }}</span>
          <span class="flex justify-end">
            <Actions :unit="item.unit" :empty="!!item.unit && !item.unit.members && !item.children" size="icon-xs" @operate="(next) => (operation = next)" />
          </span>
        </template>
        <template #empty>
          {{ placeholder }}
        </template>
      </Tree>
      <Empty v-if="empty && organization" class="border-t">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Network />
          </EmptyMedia>
          <EmptyTitle>{{ t('units.empty') }}</EmptyTitle>
          <EmptyDescription>{{ t('units.start') }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="allows({ permission: 'iam.units.write', anchors: ['organization'] })">
          <Button size="sm" @click="operation = { kind: 'create', parent: '' }">
            <Plus />
            {{ t('units.create') }}
          </Button>
        </EmptyContent>
      </Empty>
    </Panel>

    <Operations v-model="operation" />
  </Page>
</template>
