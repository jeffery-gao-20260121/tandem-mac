<script setup lang="ts">
import type { Path, Prefix } from '@tandem/models'
import { ChevronRight, Download, Folder, FolderTree } from '@lucide/vue'
import { within } from '@tandem/common'
import { columnHelper, DataTable, Level, Page, Panel, Tag } from '@tandem/components'
import { compact } from '@tandem/i18n'
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@tandem/shadcn/components/breadcrumb'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi, Link, useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import Range from '../../../components/Range.vue'
import Scope from '../../../components/Scope.vue'
import { children, lineage, scope, tree, useNamespaces } from '../../../namespaces'

interface Usage {
  users: number
  turns: number
  tokens: number
  cost: number
  skill: string
}

interface Row extends Usage {
  path: Path
  direct: boolean
  children: number
  headcount: number
}

const route = getRouteApi('/_shell/org/breakdown')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const go = useNavigate()

const { t, n } = useI18n()
const { name, trail } = useNamespaces()

const usage: Record<Path, Usage> = {
  'rd': { users: 1, turns: 210, tokens: 3200000, cost: 22.4, skill: 'code-review' },
  'rd/platform': { users: 4, turns: 980, tokens: 17100000, cost: 118.2, skill: 'code-review' },
  'rd/app': { users: 3, turns: 672, tokens: 11100000, cost: 74, skill: 'test-writer' },
  'ops': { users: 4, turns: 1104, tokens: 18200000, cost: 126.8, skill: 'sql-helper' },
  'product': { users: 3, turns: 512, tokens: 8100000, cost: 52.4, skill: 'docx' },
  'success': { users: 4, turns: 246, tokens: 3600000, cost: 21.9, skill: 'xlsx' },
  'sales': { users: 2, turns: 70, tokens: 900000, cost: 5.6, skill: 'pdf' },
  'sales/global': { users: 1, turns: 48, tokens: 600000, cost: 3.7, skill: 'pdf' },
  'legal': { users: 2, turns: 96, tokens: 1200000, cost: 8.1, skill: 'docx' },
}

const current = computed(() => scope(search.value.namespace))
const steps = computed<Prefix[]>(() => ['*', ...(current.value === '*' ? [] : lineage(current.value))])

function rollup(path: Path, direct: boolean): Row {
  const items = tree.filter((item) => (direct ? item.path === path : within(item.path, path)))
  const total = (key: 'users' | 'turns' | 'tokens' | 'cost') => items.reduce((sum, item) => sum + usage[item.path]![key], 0)
  const top = items.reduce((best, item) => (usage[item.path]!.turns > usage[best.path]!.turns ? item : best))
  return {
    path,
    direct,
    children: direct ? 0 : children(path).length,
    headcount: items.reduce((sum, item) => sum + item.direct, 0),
    users: total('users'),
    turns: total('turns'),
    tokens: total('tokens'),
    cost: total('cost'),
    skill: usage[top.path]!.skill,
  }
}

const rows = computed(() => {
  const own = tree.find((item) => item.path === current.value)
  return [...children(current.value).map((item) => rollup(item.path, false)), ...(own?.direct ? [rollup(own.path, true)] : [])]
})

const label = (row: Row) => (row.direct ? t('breakdown.direct') : name(row.path))
const rates = computed(() => rows.value.map((row) => ({ label: label(row), value: row.users / row.headcount })))

function open(row: Row) {
  if (row.children) update({ namespace: row.path })
  else go({ to: '/org/people', search: { namespace: row.path } })
}

const mark = (icon: typeof Folder) => h('span', { class: 'grid size-6 place-items-center rounded-md bg-primary/10 text-primary' }, [h(icon, { class: 'size-3.5' })])

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor('path', {
    header: () => t('term.namespace'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2 font-medium' }, [
        mark(row.original.children ? FolderTree : Folder),
        label(row.original),
        row.original.children ? h(ChevronRight, { class: 'size-3.5 text-muted-foreground' }) : null,
      ]),
  }),
  column.accessor('headcount', { header: () => t('term.headcount'), meta: { align: 'end' } }),
  column.accessor('users', { header: () => t('term.active'), meta: { align: 'end' } }),
  column.display({ id: 'rate', header: () => t('term.rate'), cell: ({ row }) => n(row.original.users / row.original.headcount, 'percent'), meta: { align: 'end' } }),
  column.accessor('turns', { header: () => t('term.turns'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.accessor('tokens', { header: () => t('term.tokens'), cell: ({ getValue }) => compact(getValue()), meta: { align: 'end' } }),
  column.accessor('cost', { header: () => t('term.cost'), cell: ({ getValue }) => n(getValue(), 'currency'), meta: { align: 'end' } }),
  column.accessor('skill', { header: () => t('term.skills'), cell: ({ getValue }) => h(Tag, { tone: 'blue' }, () => getValue()) }),
])
</script>

<template>
  <Page :title="t('shell.pages.breakdown')" :description="t('breakdown.description', { n: n(rows.length, 'integer'), scope: trail(current) })">
    <template #actions>
      <Scope :model-value="search.namespace" @update:model-value="(namespace) => update({ namespace })" />
      <Range :model-value="search.range" @update:model-value="(range) => update({ range })" />
      <Button size="sm">
        <Download />
        {{ t('ui.export') }}
      </Button>
    </template>

    <div class="flex flex-wrap items-center justify-between gap-2">
      <Breadcrumb>
        <BreadcrumbList>
          <template v-for="(step, index) in steps" :key="step">
            <BreadcrumbSeparator v-if="index" />
            <BreadcrumbItem>
              <BreadcrumbPage v-if="step === current" class="font-medium">
                {{ name(step) }}
              </BreadcrumbPage>
              <BreadcrumbLink v-else as-child>
                <Link to="/org/breakdown" :search="{ range: search.range, namespace: step === '*' ? '' : step }">
                  {{ name(step) }}
                </Link>
              </BreadcrumbLink>
            </BreadcrumbItem>
          </template>
        </BreadcrumbList>
      </Breadcrumb>
      <span class="text-xs text-muted-foreground">{{ t('breakdown.drill') }}</span>
    </div>

    <Panel :title="t('breakdown.rate')">
      <Level :items="rates" />
    </Panel>

    <Panel :title="t('breakdown.details')" flush>
      <DataTable :columns="columns" :data="rows" :sortable="false" @open="open" />
    </Panel>
  </Page>
</template>
