<script setup lang="ts">
import type { Silence } from '@tandem/models/api'
import { BellOff } from '@lucide/vue'
import { elapsed, today } from '@tandem/common'
import { Board, Breakdown, columnHelper, DataTable, Page, palette, Panel, Person, Strip } from '@tandem/components'
import { useAccess, useCollection, useFormats, usePlaceholder } from '@tandem/composables'
import { getListAdminSilencesQueryKey, getListAdminSilencesUrl, listAdminSilences, useListAdminSilences, useListAdminTokens } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { useNavigate } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames } from '../../../composables'
import { counted } from '../../../utils'

const { t, d } = useI18n()
const formats = useFormats()
const { unit } = useNames()

const allows = useAccess()
const go = useNavigate()
const reports = computed(() => allows({ permission: 'tandem.reports.read' }))

const { data: listing } = useListAdminSilences(() => ({ limit: 200 }))
const { data: valid } = useListAdminTokens(() => ({ limit: 1, state: ['active' as const] }), { query: { enabled: computed(() => allows({ permission: 'tandem.tokens.read' })) } })
const table = useCollection({ fetch: listAdminSilences, key: getListAdminSilencesQueryKey, url: getListAdminSilencesUrl, sort: [{ id: 'seen_at', desc: false }] })
const silences = computed(() => listing.value?.items)
const units = computed(() => {
  const counts = new Map<string, number>()
  for (const silence of silences.value ?? []) counts.set(unit(silence.unit), (counts.get(unit(silence.unit)) ?? 0) + 1)
  return [...counts].sort((a, b) => b[1] - a[1]).map(([label, value], index) => ({ label, value, color: palette[index % palette.length] }))
})

const placeholder = usePlaceholder({ isPending: computed(() => table.pending), error: computed(() => table.error) }, () => t('silence.empty'))
const summary = computed(() => {
  const list = silences.value ?? []
  const days = list.map((silence) => elapsed(silence.seen_at))
  const recent = list.filter((silence) => today(silence.detected_at)).length
  const parts = [
    { label: t('silence.week'), value: days.filter((day) => day < 7).length, color: palette[0] },
    { label: t('silence.fortnight'), value: days.filter((day) => day >= 7 && day < 14).length, color: palette[1] },
    { label: t('silence.longer'), value: days.filter((day) => day >= 14).length, color: palette[2] },
  ]
  const tokens = valid.value?.total ?? 0
  return [
    {
      label: t('silence.total'),
      value: formats.integer(list.length),
      parts: list.length ? counted(parts, formats.integer) : undefined,
      ticks: list.length ? undefined : { value: tokens, total: tokens, labels: [t('silence.healthy', { n: formats.integer(tokens) }), t('silence.none')] as [string, string], color: 'var(--chart-3)' },
      detail: list.length ? t('silence.checked') : t('silence.zero.total'),
    },
    {
      label: t('silence.recent'),
      value: formats.integer(recent),
      detail: recent ? t('silence.checked') : t('silence.zero.recent'),
      ticks: { value: recent, total: list.length, labels: [t('silence.fresh', { n: formats.integer(recent) }), t('silence.count', { n: formats.integer(list.length) })] as [string, string], color: 'var(--chart-2)' },
    },
  ]
})

const column = columnHelper<Silence>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.person'),
    cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }),
  }),
  column.accessor('unit', { header: () => t('term.unit'), cell: ({ getValue }) => unit(getValue()), meta: { muted: true } }),
  column.accessor('seen_at', { header: () => t('silence.seen'), cell: ({ getValue }) => h(Badge, { variant: 'orange', dot: true }, () => d(new Date(getValue()), 'time')) }),
  column.accessor('detected_at', {
    header: () => t('silence.detected'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [d(new Date(row.original.detected_at), 'date'), today(row.original.detected_at) ? h(Badge, { variant: 'red' }, () => t('silence.fresh')) : null]),
    meta: { muted: true },
  }),
  ...(reports.value
    ? [
        column.display({
          id: 'actions',
          cell: ({ row }) => h(Button, { variant: 'outline', size: 'xs', onClick: () => go({ to: '/org/members/$member', params: { member: row.original.member } }) }, () => t('silence.report')),
          meta: { align: 'end' },
        }),
      ]
    : []),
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

    <Strip :items="summary" />

    <Board class="items-stretch" :class="{ 'xl:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]': units.length }">
      <Panel :title="t('silence.list')" flush lazy>
        <DataTable
          :collection="table"
          name="silences"
          :columns="columns"
        >
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>
      <Card v-if="units.length" class="border-0 shadow-card">
        <CardHeader>
          <CardTitle>{{ t('silence.units') }}</CardTitle>
          <CardDescription>{{ t('silence.where') }}</CardDescription>
        </CardHeader>
        <CardContent>
          <Breakdown :items="units" :label="t('term.headcount')" :format="formats.integer" />
        </CardContent>
      </Card>
    </Board>
  </Page>
</template>
