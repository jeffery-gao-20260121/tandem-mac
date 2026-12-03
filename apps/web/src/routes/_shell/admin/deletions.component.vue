<script setup lang="ts">
import type { Deletion } from '@tandem/models/api'
import { elapsed } from '@tandem/common'
import { columnHelper, DataTable, Metric, Page, Panel, Person, Tag } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { useListAdminDeletions } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../composables'
import { ResolveDialog } from './-components'

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()
const allows = useAccess()

const { data: deletions, isPending, error } = useListAdminDeletions()

const placeholder = usePlaceholder({ isPending, error }, () => t('deletions.empty'))
const summary = computed(() => {
  const list = deletions.value ?? []
  const pending = list.filter((deletion) => deletion.status === 'pending')
  const oldest = Math.max(...pending.map((deletion) => elapsed(deletion.requested_at)))
  return [
    { label: t('resolution.pending'), value: formats.integer(pending.length) },
    { label: t('deletions.waiting'), value: pending.length ? t('count.days', { n: formats.integer(oldest) }, oldest) : '—' },
    { label: t('resolution.done'), value: formats.integer(list.filter((deletion) => deletion.status === 'done').length) },
    { label: t('resolution.rejected'), value: formats.integer(list.filter((deletion) => deletion.status === 'rejected').length) },
  ]
})

const handling = ref(false)
const target = ref<Deletion>()

function handle(deletion: Deletion) {
  target.value = deletion
  handling.value = true
}

const tones = { pending: 'orange', done: 'green', rejected: 'gray' } as const

const column = columnHelper<Deletion>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.person'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
  column.accessor('requested_at', { header: () => t('term.requested'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()], dot: true }, () => t(`resolution.${getValue()}`)) }),
  column.accessor('handler', { header: () => t('term.handler'), cell: ({ getValue }) => getValue() ?? '—' }),
  column.accessor('handled_at', {
    header: () => t('term.handled'),
    cell: ({ getValue }) => {
      const value = getValue()
      return value ? d(new Date(value), 'time') : '—'
    },
    meta: { muted: true },
  }),
  column.accessor('note', { header: () => t('term.note'), cell: ({ getValue }) => getValue() ?? '—', meta: { muted: true } }),
  column.display({
    id: 'handle',
    cell: ({ row }) => (row.original.status === 'pending' && allows({ permission: 'tandem.deletions.handle' }) ? h(Button, { size: 'xs', onClick: () => handle(row.original) }, () => t('ui.handle')) : null),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.deletions')" :description="t('deletions.note')">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="item in summary" :key="item.label" v-bind="item" />
    </div>

    <Panel :title="t('deletions.list')" flush>
      <DataTable :columns="columns" :data="deletions ?? []" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <ResolveDialog v-if="target" v-model:open="handling" :deletion="target" />
  </Page>
</template>
