<script setup lang="ts">
import type { Activity, Member } from '@tandem/models/api'
import { Contact } from '@lucide/vue'
import { Ago, columnHelper, DataTable, Panel, Person } from '@tandem/components'
import { useCollection, usePlaceholder } from '@tandem/composables'
import { getListMembersQueryKey, getListMembersUrl, listMembers } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Status } from '../../../../../components'
import { useNames } from '../../../../../composables'

const props = defineProps<{ path: string | null; activity: Activity[] }>()

const { t } = useI18n()
const { unit } = useNames()

const list = useCollection({
  fetch: listMembers,
  key: getListMembersQueryKey,
  url: getListMembersUrl,
  params: () => ({ unit: props.path ? [props.path] : undefined, status: ['active' as const] }),
  sort: [{ id: 'name', desc: false }],
})

const placeholder = usePlaceholder({ isPending: computed(() => list.pending), error: computed(() => list.error) }, () => t('unit.empty'))
const usage = computed(() => new Map(props.activity.map((item) => [item.email, item])))

const column = columnHelper<Member>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.member'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', {
    header: () => t('term.unit'),
    cell: ({ getValue }) => (getValue() === null ? h(Badge, { variant: 'orange' }, () => t('ui.unassigned')) : unit(getValue())),
    meta: { muted: true },
  }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => t(`account.${getValue()}`), meta: { facet: (value: string) => t(`account.${value}`) } }),
  column.display({
    id: 'plugin',
    header: () => t('term.plugin'),
    cell: ({ row }) => {
      const item = usage.value.get(row.original.email)
      return item ? h(Status, { value: item.plugin }) : h('span', { class: 'text-muted-foreground' }, '—')
    },
  }),
  column.display({
    id: 'seen',
    header: () => t('term.last'),
    cell: ({ row }) => {
      const seen = usage.value.get(row.original.email)?.seen_at
      return seen ? h(Ago, { moment: seen }) : h('span', { class: 'text-muted-foreground' }, t('ago.never'))
    },
  }),
])
</script>

<template>
  <Panel :title="t('unit.members')" :description="t('unit.listed')" flush>
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal" as-child>
        <Link to="/admin/members" :search="path ? { unit: path } : {}">
          <Contact class="text-muted-foreground" />
          {{ t('unit.roster') }}
        </Link>
      </Button>
    </template>
    <DataTable
      :collection="list"
      name="unit-members"
      :columns="columns"
    >
      <template #empty>
        {{ placeholder }}
      </template>
    </DataTable>
  </Panel>
</template>
