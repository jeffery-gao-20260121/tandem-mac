<script setup lang="ts">
import type { Activity, Member } from '@tandem/models/api'
import { Contact, Search } from '@lucide/vue'
import { Ago, columnHelper, DataTable, Panel, Person, Tag } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { useListMembers } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@tandem/shadcn/components/input-group'
import { Link } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Status } from '../../../../../components'
import { useNames } from '../../../../../composables'

const props = defineProps<{ path: string | null; activity: Activity[] }>()

const { t } = useI18n()
const { unit } = useNames()

const { data: members, isPending, error } = useListMembers(() => (props.path ? { unit: props.path, status: 'active' } : { status: 'active' }))

const placeholder = usePlaceholder({ isPending, error }, () => t('unit.empty'))
const query = ref('')
const usage = computed(() => new Map(props.activity.map((item) => [item.email, item])))

const column = columnHelper<Member>()
const columns = column.columns([
  column.accessor((member) => `${member.name} ${member.email}`, {
    id: 'member',
    header: () => t('term.member'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', {
    header: () => t('term.unit'),
    cell: ({ getValue }) => (getValue() === null ? h(Tag, { tone: 'orange' }, () => t('ui.unassigned')) : unit(getValue())),
    enableGlobalFilter: false,
    meta: { muted: true },
  }),
  column.accessor('account', { header: () => t('term.account'), cell: ({ getValue }) => t(`account.${getValue()}`), enableGlobalFilter: false }),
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
      <InputGroup class="h-8 w-52">
        <InputGroupInput
          :model-value="query"
          class="text-[13px]"
          :placeholder="t('members.search')"
          :aria-label="t('members.search')"
          @update:model-value="(value: string | number) => (query = String(value))"
        />
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
      </InputGroup>
      <Button variant="outline" size="sm" class="font-normal" as-child>
        <Link to="/admin/members" :search="path ? { unit: path } : {}">
          <Contact class="text-muted-foreground" />
          {{ t('unit.roster') }}
        </Link>
      </Button>
    </template>
    <DataTable :columns="columns" :data="members ?? []" :search="query" :sortable="false">
      <template #empty>
        {{ placeholder }}
      </template>
    </DataTable>
  </Panel>
</template>
