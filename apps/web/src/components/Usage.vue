<script setup lang="ts">
import type { Bar, Series } from '@tandem/components'
import type { Category, Figure, GetMyReportParams } from '@tandem/models/api'
import { Award, ChartNoAxesColumn, CircleAlert, Flame, Plug, Sparkles, Zap } from '@lucide/vue'
import { bounds, midnight } from '@tandem/common'
import { Bars, Chart, columnHelper, DataTable, Delta, Heatmap, Metric, palette, Panel } from '@tandem/components'
import { useFormats } from '@tandem/composables'
import { code } from '@tandem/queries'
import { useGetMyReport, useGetOrgMemberReport } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { keepPreviousData } from '@tanstack/vue-query'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFigures, useHours, useModels } from '../composables'
import Sessions from './Sessions.vue'

const props = withDefaults(defineProps<{ range: NonNullable<GetMyReportParams['range']>; email?: string; scope?: string }>(), { email: undefined, scope: undefined })

const { t, d } = useI18n()
const formats = useFormats()

const options = { query: { placeholderData: keepPreviousData } }
const { data: report, error, isPlaceholderData } = props.email === undefined
  ? useGetMyReport(() => ({ range: props.range }), options)
  : useGetOrgMemberReport(() => encodeURIComponent(props.email ?? ''), () => ({ scope: props.scope, range: props.range }), options)

const { tiles, figure, labels, titles, partial, label, change } = useFigures(report)
const { mix, costs } = useModels(() => report.value?.models)
const hours = useHours(report)

const loading = computed(() => !report.value && !error.value)
const failure = computed(() => (!report.value && error.value ? t(`error.${code(error.value)}`) : undefined))
const message = (empty: boolean) => failure.value ?? (empty ? t('report.quiet') : undefined)
const silent = computed(() => !!report.value && report.value.days.every((day) => !day.turns))

const pick = (names: Figure['name'][]) => computed(() => names.flatMap((name) => tiles.value[name] ?? []))
const headline = pick(['turns', 'active_days', 'sessions', 'tokens', 'cost', 'turns_per_session', 'cache_hit_rate', 'tool_success_rate'])
const quality = pick(['interruption_rate', 'subagents'])

const named = (date: string) => `${d(midnight(date), 'day')} ${d(midnight(date), 'weekday')}`
const days = computed(() => {
  const span = report.value?.range
  return (report.value?.days ?? []).filter((day) => !!span && day.date >= span.from && day.date <= span.to)
})
const turns = computed(() => figure('turns'))
const daily = computed(() => (turns.value?.value ?? 0) / Math.max(1, report.value?.range.elapsed ?? 1))
const pace = computed(() => (turns.value ? change(turns.value) : undefined))
const activity = computed(() => ({
  labels: days.value.map((day) => (days.value.length <= 7 ? d(midnight(day.date), 'weekday') : midnight(day.date).getDay() === 1 ? d(midnight(day.date), 'week') : '')),
  titles: days.value.map((day) => named(day.date)),
  series: [
    { key: 'turns', label: label('turns'), color: palette[0], mark: 'bar', values: days.value.map((day) => day.turns) },
    { key: 'average', label: t('report.average'), color: palette[1], mark: 'line', values: days.value.map((day) => day.average) },
  ] satisfies Series[],
}))

const calendar = computed(() => {
  const all = report.value?.days ?? []
  const columns = Math.ceil(all.length / 7)
  return {
    values: all.map((day) => day.turns),
    rows: 7,
    columns,
    layout: 'column' as const,
    rowLabels: all.slice(0, 7).map((day, row) => (row % 2 || row > 5 ? '' : d(midnight(day.date), 'weekday'))),
    columnLabels: Array.from({ length: columns }, (_, column) => {
      const first = all.slice(column * 7, column * 7 + 7).find((day) => midnight(day.date).getDate() === 1)
      return first && column < columns - 2 ? d(midnight(first.date), 'month') : ''
    }),
    titles: all.map((day) => `${d(midnight(day.date), 'date')} ${d(midnight(day.date), 'weekday')}`),
    label: label('turns'),
    caption: t('report.yearly', { n: all.filter((day) => day.turns).length }),
  }
})

const lengths = computed(() => {
  const buckets = report.value?.lengths ?? []
  return {
    labels: buckets.map(bounds),
    titles: buckets.map((bucket) => t('report.bucket', { range: bounds(bucket) })),
    series: [{ key: 'count', label: label('sessions'), color: palette[0], mark: 'bar', values: buckets.map((bucket) => bucket.count) }] satisfies Series[],
  }
})

const tokens = computed(() => (report.value?.tokens ?? []).map((item, index) => ({ key: item.name, label: label(item.name), color: palette[index], mark: 'bar' as const, values: item.series })))

function rank(items: Array<{ label: string; value: number }>): Bar[] {
  const sorted = [...items].sort((a, b) => b.value - a.value)
  const total = sorted.reduce((sum, item) => sum + item.value, 0) || 1
  const shown = sorted.length > 8 ? [...sorted.slice(0, 7), { label: t('ui.other'), value: sorted.slice(7).reduce((sum, item) => sum + item.value, 0) }] : sorted
  return shown.map((item) => ({ ...item, detail: formats.ratio(item.value / total) }))
}
const folders = computed(() => rank((report.value?.folders ?? []).map((item) => ({ label: item.folder ?? t('report.unfiled'), value: item.turns }))))
const skills = computed(() => rank((report.value?.skills ?? []).map((item) => ({ label: item.name, value: item.calls }))))
const connectors = computed(() => rank((report.value?.connectors ?? []).map((item) => ({ label: item.name, value: item.calls }))))

const records = computed(() => {
  const value = report.value?.records
  if (!value) return []
  return [
    { label: t('report.current'), icon: Flame, value: t('count.days', { n: value.current_streak }, value.current_streak), detail: '' },
    { label: t('report.longest'), icon: Award, value: t('count.days', { n: value.longest_streak }, value.longest_streak), detail: '' },
    {
      label: t('report.best'),
      icon: Zap,
      value: value.busiest ? t('count.turns', { n: formats.integer(value.busiest.turns) }, value.busiest.turns ?? 0) : '—',
      detail: value.busiest ? named(value.busiest.date) : '',
    },
    { label: t('report.favorite'), icon: Sparkles, value: value.skill?.name ?? '—', detail: value.skill ? t('count.calls', { n: formats.integer(value.skill.calls) }, value.skill.calls) : '' },
  ]
})

const success = (category: Category) => (category.calls ? (category.calls - category.failures) / category.calls : null)
const column = columnHelper<Category>()
const columns = column.columns([
  column.accessor('category', { header: () => t('report.category'), cell: ({ getValue }) => t(`tool.${getValue()}`) }),
  column.accessor('calls', { header: () => t('report.calls'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
  column.display({
    id: 'success',
    header: () => label('tool_success_rate'),
    cell: ({ row }) => {
      const rate = success(row.original)
      return rate !== null && rate < 0.95 ? h('span', { class: 'inline-flex items-center gap-1 text-bad' }, [h(CircleAlert, { class: 'size-3.5', 'aria-hidden': 'true' }), formats.ratio(rate)]) : formats.ratio(rate)
    },
    meta: { align: 'end' },
  }),
  column.accessor('median', { header: () => t('report.median'), cell: ({ getValue }) => formats.duration(getValue()), meta: { align: 'end' } }),
  column.accessor('p90', { header: 'P90', cell: ({ getValue }) => formats.duration(getValue()), meta: { align: 'end' } }),
])
</script>

<template>
  <Empty v-if="silent" class="border bg-card">
    <EmptyHeader>
      <EmptyMedia variant="icon">
        <ChartNoAxesColumn />
      </EmptyMedia>
      <EmptyTitle>{{ t('report.empty') }}</EmptyTitle>
      <EmptyDescription>{{ t(email === undefined ? 'report.start' : 'report.absent') }}</EmptyDescription>
    </EmptyHeader>
    <EmptyContent v-if="email === undefined">
      <Button size="sm" as-child>
        <Link to="/me/plugin">
          <Plug />
          {{ t('shell.actions.link') }}
        </Link>
      </Button>
    </EmptyContent>
  </Empty>

  <div v-else class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
    <div v-if="!failure" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <template v-if="report">
        <Metric v-for="tile in headline" :key="tile.label" v-bind="tile" />
      </template>
      <template v-else>
        <Skeleton v-for="index in 8" :key="index" class="h-32 rounded-xl bg-foreground/6" />
      </template>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <Panel class="lg:col-span-2" :title="t('report.activity')" :description="t('report.daily')" :loading="loading" :message="message(!days.some((day) => day.turns))">
        <template v-if="report" #actions>
          <div class="flex flex-col items-end gap-1">
            <span class="text-lg leading-none font-semibold">{{ t('report.rate', { n: formats.decimal(daily) }) }}</span>
            <Delta v-if="pace" :change="pace" class="text-xs" />
          </div>
        </template>
        <Chart v-bind="activity" :format="formats.integer" :height="220" />
      </Panel>
      <Panel :title="t('report.records')" :description="t('report.history')" :loading="loading" :message="failure">
        <dl class="-my-1 flex flex-1 flex-col justify-center divide-y">
          <div v-for="record in records" :key="record.label" class="flex min-w-0 items-center gap-3 py-3">
            <dt class="flex shrink-0 items-center gap-2 text-muted-foreground">
              <span class="grid size-8 place-items-center rounded-lg bg-muted" aria-hidden="true">
                <component :is="record.icon" class="size-4" />
              </span>
              {{ record.label }}
            </dt>
            <dd class="min-w-0 flex-1 text-right">
              <p class="truncate text-base font-semibold tracking-tight" :title="record.value">
                {{ record.value }}
              </p>
              <p v-if="record.detail" class="truncate text-xs text-muted-foreground">
                {{ record.detail }}
              </p>
            </dd>
          </div>
        </dl>
      </Panel>
    </div>

    <Panel :title="t('report.calendar')" :description="t('report.year')" :loading="loading" :message="failure">
      <Heatmap v-bind="calendar" :format="formats.integer" />
    </Panel>

    <div class="grid gap-4 lg:grid-cols-3">
      <Panel class="lg:col-span-2" :title="t('report.hours')" :description="t('report.rhythm')" :loading="loading" :message="message(!hours.values.some(Boolean))">
        <Heatmap v-bind="hours" :format="formats.integer" />
      </Panel>
      <Panel :title="t('report.lengths')" :description="t('report.grouping')" :loading="loading" :message="message(!lengths.series[0]?.values.some(Boolean))">
        <Chart v-bind="lengths" :format="formats.integer" :height="200" />
      </Panel>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <Panel :title="t('report.tokens')" :description="t('report.composition')" :loading="loading" :message="message(!tokens.some((item) => item.values.some(Boolean)))">
        <Chart :labels="labels" :titles="titles" :series="tokens" :partial="partial" :format="formats.tokens" :height="200" />
      </Panel>
      <Panel :title="t('report.models')" :description="t('report.mix')" :loading="loading" :message="message(!mix.length)">
        <Chart :labels="labels" :titles="titles" :series="mix" :partial="partial" :format="formats.tokens" :height="200" />
      </Panel>
      <Panel :title="t('report.costs')" :description="t('report.pricing')" :loading="loading" :message="message(!costs.length)">
        <Bars :items="costs" :label="label('cost')" :format="formats.currency" />
      </Panel>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <Panel class="lg:col-span-2" :title="t('report.tools')" :description="t('report.toolkit')" flush :loading="loading" :message="message(!report?.categories.length)">
        <DataTable :columns="columns" :data="report?.categories ?? []" :sort="[{ id: 'calls', desc: true }]" />
      </Panel>
      <div class="grid content-start gap-4">
        <template v-if="report">
          <Metric v-for="tile in quality" :key="tile.label" v-bind="tile" />
        </template>
        <template v-else-if="loading">
          <Skeleton v-for="index in 2" :key="index" class="h-32 rounded-xl bg-foreground/6" />
        </template>
      </div>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <Panel :title="t('report.folders')" :description="t('report.share')" :loading="loading" :message="message(!folders.length)">
        <Bars :items="folders" :label="label('turns')" :format="formats.integer" />
      </Panel>
      <Panel :title="t('report.skills')" :description="t('report.calling')" :loading="loading" :message="message(!skills.length)">
        <Bars :items="skills" :label="t('report.calls')" :format="formats.integer" />
      </Panel>
      <Panel :title="t('report.connectors')" :description="t('report.calling')" :loading="loading" :message="message(!connectors.length)">
        <Bars :items="connectors" :label="t('report.calls')" :format="formats.integer" />
      </Panel>
    </div>

    <Sessions :range="range" :email="email" :scope="scope" />
  </div>
</template>
