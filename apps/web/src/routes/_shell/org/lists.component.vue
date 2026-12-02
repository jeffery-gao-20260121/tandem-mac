<script setup lang="ts">
import type { Path, Status } from '@tandem/models'
import { Download } from '@lucide/vue'
import { within } from '@tandem/common'
import { columnHelper, DataTable, Page, Panel, Person, Segment } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { Cohort } from '@tandem/models'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Health, Scope } from '../../../components'
import { useNamespaces } from '../../../composables'
import { scope } from '../../../utils'

interface Entry {
  name: string
  color: string
  namespace: Path
  turns: number
  last: string
  status: Status
}

const route = getRouteApi('/_shell/org/lists')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, n } = useI18n()

const kinds = useOptions('cohort', Cohort.options)
const { trail } = useNamespaces()

const lists = computed<Record<Cohort, Entry[]>>(() => ({
  heavy: [
    { name: 'Wang Lei', color: 'var(--chart-2)', namespace: 'rd/platform', turns: 642, last: t('ago.minute', { n: 8 }), status: 'active' },
    { name: 'Ye Qing', color: 'var(--chart-3)', namespace: 'ops', turns: 588, last: t('ago.minute', { n: 25 }), status: 'active' },
    { name: 'Su Hang', color: 'var(--chart-1)', namespace: 'ops', turns: 534, last: t('ago.hour', { n: 1 }), status: 'active' },
  ],
  low: [
    { name: 'Luo Jia', color: 'var(--chart-4)', namespace: 'product', turns: 3, last: t('ago.day', { n: 3 }), status: 'active' },
    { name: 'Jiang Wen', color: 'var(--chart-2)', namespace: 'sales/global', turns: 2, last: t('ago.day', { n: 4 }), status: 'active' },
    { name: 'Feng Yang', color: 'var(--chart-3)', namespace: 'success', turns: 1, last: t('ago.day', { n: 5 }), status: 'active' },
  ],
  idle: [
    { name: 'Zheng Nan', color: 'var(--chart-1)', namespace: 'rd/platform', turns: 0, last: t('ago.day', { n: 8 }), status: 'idle' },
    { name: 'Liang Chen', color: 'var(--chart-3)', namespace: 'product', turns: 0, last: t('ago.day', { n: 14 }), status: 'idle' },
    { name: 'He Jing', color: 'var(--chart-4)', namespace: 'rd/app', turns: 0, last: t('ago.never'), status: 'missing' },
    { name: 'Cao Lin', color: 'var(--chart-5)', namespace: 'success', turns: 0, last: t('ago.never'), status: 'missing' },
  ],
}))

const column = columnHelper<Entry>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.member'), cell: ({ row }) => h(Person, { name: row.original.name, color: row.original.color }) }),
  column.accessor('namespace', { header: () => t('term.namespace'), cell: ({ getValue }) => trail(getValue()), meta: { muted: true } }),
  column.accessor('turns', { header: () => t('term.weekly'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.accessor('last', { header: () => t('term.last'), meta: { muted: true } }),
  column.accessor('status', { header: () => t('term.plugin'), cell: ({ getValue }) => h(Health, { value: getValue() }) }),
])
</script>

<template>
  <Page :title="t('shell.pages.lists')" :description="t('lists.description')">
    <template #actions>
      <Scope :model-value="search.namespace" @update:model-value="(namespace) => update({ namespace })" />
      <Button size="sm">
        <Download />
        {{ t('ui.export') }}
      </Button>
    </template>

    <Panel :title="t(`cohort.${search.kind}`)" flush>
      <template #actions>
        <span class="hidden text-xs text-muted-foreground lg:inline">{{ t(`lists.${search.kind}`) }}</span>
        <Segment :model-value="search.kind" :options="kinds" :label="t('shell.pages.lists')" @update:model-value="(kind) => update({ kind })" />
      </template>
      <DataTable :columns="columns" :data="lists[search.kind].filter((entry) => within(entry.namespace, scope(search.namespace)))" :sortable="false" />
    </Panel>
  </Page>
</template>
