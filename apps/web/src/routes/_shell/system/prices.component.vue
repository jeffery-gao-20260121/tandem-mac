<script setup lang="ts">
import type { Price } from '@tandem/models/api'
import { CircleAlert, Plus, RefreshCw } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { columnHelper, Confirm, DataTable, Page, Panel } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { useDeleteSystemPrice, useListSystemPrices, useListUnpricedModels } from '@tandem/queries/api'
import { Alert, AlertDescription, AlertTitle } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PriceDialog, RecomputeDialog } from './-components'

const { t, n, d } = useI18n()

const { data: prices, isPending, error } = useListSystemPrices()
const { data: unpriced } = useListUnpricedModels()
const { mutate: remove } = useDeleteSystemPrice()

const placeholder = usePlaceholder({ isPending, error }, () => t('prices.empty'))

const editing = ref(false)
const recomputing = ref(false)
const confirming = ref(false)
const draft = ref<Partial<Price>>({})
const subject = ref<Price>()

const day = (value: string) => d(midnight(value), 'date')

function edit(price: Partial<Price>) {
  draft.value = price
  editing.value = true
}

function ask(price: Price) {
  subject.value = price
  confirming.value = true
}

const rate = (value: number) => n(value, 'currency')

const column = columnHelper<Price>()
const columns = column.columns([
  column.accessor('model', { header: () => t('term.model'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()) }),
  column.accessor('effective', { header: () => t('term.effective'), cell: ({ getValue }) => day(getValue()), meta: { muted: true } }),
  column.accessor('input', { header: () => t('term.input'), cell: ({ getValue }) => rate(getValue()) }),
  column.accessor('output', { header: () => t('term.output'), cell: ({ getValue }) => rate(getValue()) }),
  column.accessor('cache_read', { header: () => t('term.read'), cell: ({ getValue }) => rate(getValue()) }),
  column.accessor('cache_write_5m', { header: () => t('term.short'), cell: ({ getValue }) => rate(getValue()) }),
  column.accessor('cache_write_1h', { header: () => t('term.long'), cell: ({ getValue }) => rate(getValue()) }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1.5' }, [
        h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original) }, () => t('ui.edit')),
        h(Button, { variant: 'outline', size: 'xs', onClick: () => ask(row.original) }, () => t('ui.delete')),
      ]),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.system.prices')" :description="t('prices.note')">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="recomputing = true">
        <RefreshCw class="text-muted-foreground" />
        {{ t('prices.recompute') }}
      </Button>
      <Button size="sm" @click="edit({})">
        <Plus />
        {{ t('prices.add') }}
      </Button>
    </template>

    <Alert v-if="unpriced?.length" variant="warning" class="px-5 py-4">
      <CircleAlert />
      <AlertTitle>{{ t('prices.missing', unpriced.length) }}</AlertTitle>
      <AlertDescription>
        <ul class="mt-1 grid w-full gap-2">
          <li v-for="item in unpriced" :key="item.model" class="flex flex-wrap items-center gap-3">
            <span class="min-w-0 flex-1">{{ t('prices.unknown', { model: item.model, turns: t('count.turns', item.turns), time: d(new Date(item.seen_at), 'time') }) }}</span>
            <Button size="xs" @click="edit({ model: item.model })">
              {{ t('prices.fill') }}
            </Button>
          </li>
        </ul>
      </AlertDescription>
    </Alert>

    <Panel :title="t('prices.title')" flush>
      <DataTable :columns="columns" :data="prices ?? []" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <PriceDialog v-model:open="editing" :price="draft" />
    <RecomputeDialog v-model:open="recomputing" />

    <Confirm v-model:open="confirming" :title="subject ? t('prices.remove.title', { model: subject.model, date: day(subject.effective) }) : ''" :description="t('prices.remove.detail')" :action="t('ui.delete')" @confirm="subject && remove({ model: subject.model, effective: subject.effective })" />
  </Page>
</template>
