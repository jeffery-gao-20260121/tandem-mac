<script setup lang="ts">
import { BellOff } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel, Person, Tag } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNamespaces } from '../../../composables'

interface Silent {
  name: string
  color: string
  namespace: string
  seen: string
  days: number
  hint: string
}

const { t } = useI18n()
const { trail } = useNamespaces()

const silent = computed<Silent[]>(() => [
  { name: 'Zheng Nan', color: 'var(--chart-1)', namespace: trail('rd/platform'), seen: t('ago.day', { n: 6 }), days: 7, hint: '…e51c' },
  { name: 'Fang Zhou', color: 'var(--chart-3)', namespace: trail('ops'), seen: t('ago.day', { n: 5 }), days: 6, hint: '…40ab' },
])

const column = columnHelper<Silent>()
const columns = column.columns([
  column.accessor('name', { header: () => t('term.person'), cell: ({ row }) => h(Person, { name: row.original.name, color: row.original.color }) }),
  column.accessor('namespace', { header: () => t('term.namespace'), meta: { muted: true } }),
  column.accessor('seen', { header: () => t('term.seen'), cell: ({ getValue }) => h(Tag, { tone: 'orange', dot: true }, () => getValue()) }),
  column.accessor('days', { header: () => t('term.workdays') }),
  column.accessor('hint', { header: () => t('term.token'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()) }),
  column.display({ id: 'notify', cell: () => h(Button, { variant: 'outline', size: 'xs' }, () => t('silence.remind')) }),
])
</script>

<template>
  <Page :title="t('shell.pages.silence')" :description="t('silence.rule')">
    <section class="flex items-center gap-3 rounded-xl border border-primary/20 bg-primary/4 px-5 py-4">
      <span class="grid size-9 shrink-0 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
        <BellOff class="size-4" />
      </span>
      <p class="text-muted-foreground">
        {{ t('silence.detail') }}
      </p>
    </section>

    <Panel :title="t('silence.list')" flush>
      <template #actions>
        <Tag tone="red">
          {{ t('count.people', silent.length) }}
        </Tag>
      </template>
      <DataTable :columns="columns" :data="silent" :sortable="false" />
    </Panel>
  </Page>
</template>
