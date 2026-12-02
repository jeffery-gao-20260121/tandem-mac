<script setup lang="ts">
import type { Resolution } from '@tandem/models'
import { columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'

interface Deletion {
  name: string
  color: string
  requested: string
  status: Resolution
  handler: string
  handled: string
  note: string
}

const { t } = useI18n()

const tones = { pending: 'orange', done: 'green', rejected: 'gray' } as const

const deletions = computed<Deletion[]>(() => [
  { name: 'Luo Jia', color: 'var(--chart-4)', requested: t('ago.day', { n: 2 }), status: 'pending', handler: '—', handled: '—', note: '—' },
  { name: 'Qian Jin', color: 'var(--chart-5)', requested: t('ago.day', { n: 20 }), status: 'done', handler: 'Chen Mo', handled: t('ago.day', { n: 18 }), note: t('sample.left') },
  { name: 'Feng Yang', color: 'var(--chart-3)', requested: t('ago.day', { n: 26 }), status: 'done', handler: 'Chen Mo', handled: t('ago.day', { n: 25 }), note: '—' },
])

const column = columnHelper<Deletion>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.person'), cell: ({ row }) => h(Person, { name: row.original.name, color: row.original.color }) }),
  column.accessor('requested', { header: () => t('term.requested'), meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()], dot: true }, () => t(`resolution.${getValue()}`)) }),
  column.accessor('handler', { header: () => t('term.handler') }),
  column.accessor('handled', { header: () => t('term.handled'), meta: { muted: true } }),
  column.accessor('note', { header: () => t('term.note'), meta: { muted: true } }),
  column.display({
    id: 'handle',
    cell: ({ row }) => (row.original.status === 'pending' ? h(Button, { size: 'xs' }, () => t('ui.handle')) : null),
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.deletions')" :description="t('deletions.note')">
    <Panel :title="t('deletions.list')" flush>
      <DataTable :columns="columns" :data="deletions" :sortable="false" />
    </Panel>
  </Page>
</template>
