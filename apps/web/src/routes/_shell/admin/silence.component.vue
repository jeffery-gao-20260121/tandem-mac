<script setup lang="ts">
import type { Silence } from '@tandem/models/api'
import { BellOff } from '@lucide/vue'
import { elapsed, today } from '@tandem/common'
import { columnHelper, DataTable, Metric, Page, Panel, Person, Tag } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { useListAdminSilences } from '@tandem/queries/api'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../composables'

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const { data: silences, isPending, error } = useListAdminSilences()

const placeholder = usePlaceholder({ isPending, error }, () => t('silence.empty'))
const summary = computed(() => {
  const list = silences.value ?? []
  const days = list.map((silence) => elapsed(silence.seen_at))
  return [
    { label: t('silence.total'), value: formats.integer(list.length), detail: t('silence.today', { n: formats.integer(list.filter((silence) => today(silence.detected_at)).length) }) },
    { label: t('silence.week'), value: formats.integer(days.filter((day) => day < 7).length) },
    { label: t('silence.fortnight'), value: formats.integer(days.filter((day) => day >= 7 && day < 14).length) },
    { label: t('silence.longer'), value: formats.integer(days.filter((day) => day >= 14).length) },
  ]
})

const column = columnHelper<Silence>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.person'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
  column.accessor('seen_at', { header: () => t('silence.seen'), cell: ({ getValue }) => h(Tag, { tone: 'orange', dot: true }, () => d(new Date(getValue()), 'time')) }),
  column.accessor('detected_at', {
    header: () => t('silence.detected'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [d(new Date(row.original.detected_at), 'date'), today(row.original.detected_at) ? h(Tag, { tone: 'red' }, () => t('silence.fresh')) : null]),
    meta: { muted: true },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.silence')" :description="t('silence.rule')">
    <section class="flex items-center gap-3 rounded-xl border border-primary/20 bg-primary/4 px-5 py-4">
      <span class="grid size-9 shrink-0 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
        <BellOff class="size-4" />
      </span>
      <p class="text-muted-foreground">
        {{ t('silence.detail') }}
      </p>
    </section>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="item in summary" :key="item.label" v-bind="item" />
    </div>

    <Panel :title="t('silence.list')" flush>
      <DataTable :columns="columns" :data="silences ?? []" :sortable="false">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
