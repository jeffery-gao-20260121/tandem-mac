<script setup lang="ts">
import { CircleAlert, Plus, RefreshCw } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'

interface Price {
  model: string
  effective: string
  input: string
  output: string
  read: string
  short: string
  long: string
}

const { t, n, d } = useI18n()

const prices = computed<Price[]>(() =>
  [
    { model: 'claude-opus-4-5', input: 5, output: 25, read: 0.5, short: 6.25, long: 10 },
    { model: 'claude-sonnet-4-5', input: 3, output: 15, read: 0.3, short: 3.75, long: 6 },
    { model: 'claude-haiku-4-5', input: 1, output: 5, read: 0.1, short: 1.25, long: 2 },
  ].map((price) => ({
    model: price.model,
    effective: d(new Date('2026-06-01T00:00'), 'date'),
    input: n(price.input, 'currency'),
    output: n(price.output, 'currency'),
    read: n(price.read, 'currency'),
    short: n(price.short, 'currency'),
    long: n(price.long, 'currency'),
  })),
)

const column = columnHelper<Price>()
const columns = column.columns([
  column.accessor('model', { header: () => t('term.model'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()) }),
  column.accessor('effective', { header: () => t('term.effective'), meta: { muted: true } }),
  column.accessor('input', { header: () => t('term.input') }),
  column.accessor('output', { header: () => t('term.output') }),
  column.accessor('read', { header: () => t('term.read') }),
  column.accessor('short', { header: () => t('term.short') }),
  column.accessor('long', { header: () => t('term.long') }),
  column.display({ id: 'edit', cell: () => h(Button, { variant: 'outline', size: 'xs' }, () => t('ui.edit')) }),
])
</script>

<template>
  <Page :title="t('shell.pages.prices')" :description="t('prices.note')">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal">
        <RefreshCw class="text-muted-foreground" />
        {{ t('prices.recompute') }}
      </Button>
      <Button size="sm">
        <Plus />
        {{ t('prices.add') }}
      </Button>
    </template>

    <section class="flex flex-wrap items-center gap-3 rounded-xl border border-[#fcd9b6] bg-[#fff8f1] px-5 py-4">
      <span class="grid size-9 shrink-0 place-items-center rounded-full bg-[#ffedd5] text-[#c2410c]" aria-hidden="true">
        <CircleAlert class="size-4" />
      </span>
      <span class="min-w-0 flex-1 leading-tight">
        <span class="block font-semibold">{{ t('prices.missing', 1) }}</span>
        <span class="mt-1 block text-xs text-muted-foreground">{{ t('prices.unknown', { model: 'claude-sonnet-5', turns: t('count.turns', 412), time: t('ago.day', { n: 3 }) }) }}</span>
      </span>
      <Button size="sm">
        {{ t('prices.fill') }}
      </Button>
    </section>

    <Panel :title="t('prices.title')" flush>
      <DataTable :columns="columns" :data="prices" :sortable="false" />
    </Panel>
  </Page>
</template>
