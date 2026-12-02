<script setup lang="ts">
import type { Prefix } from '@tandem/models'
import { Folder, FolderTree, KeyRound, Plus, SlidersHorizontal, Users } from '@lucide/vue'
import { Board, columnHelper, DataTable, Metric, Page, Panel, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNamespaces } from '../../../../composables'
import { children, grants, headcount, policies, tree } from '../../../../utils'

interface Row {
  prefix: Prefix
  people: number
  grants: number
  policies: number
  children: Row[]
}

const { t, n } = useI18n()
const { name } = useNamespaces()
const navigate = useNavigate()

const build = (prefix: Prefix): Row => ({
  prefix,
  people: headcount(prefix),
  grants: grants.filter((grant) => grant.prefix === prefix).length,
  policies: policies.filter((policy) => policy.prefix === prefix).length,
  children: children(prefix).map((item) => build(item.path)),
})

const rows = computed(() => [build('*')])

const metrics = computed(() => [
  { label: t('namespaces.metrics.namespaces'), icon: FolderTree, value: n(tree.length, 'integer') },
  { label: t('namespaces.metrics.people'), icon: Users, value: n(headcount('*'), 'integer') },
  { label: t('namespaces.metrics.grants'), icon: KeyRound, value: n(grants.length, 'integer') },
  { label: t('namespaces.metrics.policies'), icon: SlidersHorizontal, value: n(policies.filter((policy) => policy.prefix !== '*').length, 'integer') },
])

function source(row: Row) {
  if (row.prefix === '*') return h(Tag, { tone: 'blue' }, () => t('namespaces.defaults'))
  if (row.policies) return h(Tag, { tone: 'orange' }, () => t('namespaces.local', { n: row.policies }))
  return h(Tag, () => t('namespaces.inherit'))
}

const open = (row: Row) => navigate({ to: '/admin/namespaces/$', params: { _splat: row.prefix } })

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor('prefix', {
    header: () => t('term.namespace'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2.5' }, [
        h('span', { class: 'grid size-7 shrink-0 place-items-center rounded-md bg-primary/10 text-primary' }, [h(row.original.children.length ? FolderTree : Folder, { class: 'size-3.5' })]),
        h('span', { class: 'flex flex-col' }, [
          h('span', { class: 'font-medium' }, name(row.original.prefix)),
          h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.prefix),
        ]),
      ]),
  }),
  column.accessor('people', { header: () => t('term.headcount'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.display({ id: 'children', header: () => t('term.children'), cell: ({ row }) => n(row.original.children.length, 'integer'), meta: { align: 'end' } }),
  column.accessor('grants', { header: () => t('term.grants'), meta: { align: 'end' } }),
  column.display({ id: 'policies', header: () => t('namespace.policies'), cell: ({ row }) => source(row.original) }),
])
</script>

<template>
  <Page :title="t('shell.pages.namespaces')" :description="t('namespaces.description', { namespaces: n(tree.length, 'integer'), people: n(headcount('*'), 'integer') })">
    <template #actions>
      <Button size="sm">
        <Plus />
        {{ t('namespaces.add') }}
      </Button>
    </template>

    <Board class="sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </Board>

    <Panel :title="t('namespaces.tree')" flush>
      <template #actions>
        <span class="hidden text-xs text-muted-foreground lg:inline">{{ t('namespaces.note') }}</span>
      </template>
      <DataTable :columns="columns" :data="rows" :children="(row) => row.children" :sortable="false" @open="open" />
    </Panel>
  </Page>
</template>
