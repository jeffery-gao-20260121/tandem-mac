<script setup lang="ts">
import type { Compare, Range } from '@tandem/models'
import { Award, CalendarCheck, CircleAlert, CircleDollarSign, Coins, Flame, Folder, Layers, Sparkles, Zap } from '@lucide/vue'
import { Bars, Board, Donut, Heatmap, Panel, Segment, Split, Tag, Treemap } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { compact } from '@tandem/i18n'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

interface Session {
  started: Date
  project: string
  turns: number
  tokens: number
  cost: number
}

const props = withDefaults(defineProps<{ range?: Range; compare?: Compare }>(), { range: 'week', compare: 'previous' })

const { t, n, d } = useI18n()

const today = new Date(2026, 11, 1)
const noise = (seed: number) => {
  const value = Math.sin(seed * 127.1 + 311.7) * 43758.5453
  return value - Math.floor(value)
}

const calendar = Array.from({ length: 52 * 7 }, (_day, index) => {
  const date = new Date(2026, 10, 30 - 51 * 7 + index)
  if (date > today) return { date, value: null }
  const weekend = date.getDay() % 6 === 0
  const holiday = date.getMonth() === 9 && date.getDate() <= 7
  const quiet = holiday || noise(index + 7) < (weekend ? 0.6 : index > 330 ? 0 : 0.08)
  const level = 20 + (index / 364) * 80
  return { date, value: quiet ? 0 : Math.round(level * (weekend ? 0.35 : 0.55 + noise(index))) }
})

type Day = (typeof calendar)[number]

const sum = (days: Day[]) => days.reduce((total, day) => total + (day.value ?? 0), 0)
const mean = (days: Day[]) => sum(days) / Math.max(1, days.filter((day) => day.value !== null).length)
const heaviest = (days: Day[]) => days.reduce((best, day) => ((day.value ?? 0) > (best.value ?? 0) ? day : best))
const turns = (value: number) => t('count.turns', { n: n(value, 'integer') }, value)
const named = (date: Date) => `${d(date, 'day')} ${d(date, 'weekday')}`

const size = computed(() => (props.range === 'recent' ? 28 : 7))
const end = computed(() => calendar.length - (props.range === 'previous' ? 7 : 0))
const slice = computed(() => calendar.slice(end.value - size.value, end.value))
const before = computed(() => calendar.slice(end.value - 2 * size.value, end.value - size.value))
const total = computed(() => sum(slice.value))
const average = computed(() => Math.round(mean(slice.value)))
const change = computed(() => mean(slice.value) / mean(before.value) - 1)
const peak = computed(() => heaviest(slice.value))
const period = computed(() => `${d(slice.value[0]!.date, 'day')} – ${d(slice.value.at(-1)!.date, 'day')}`)
const marker = computed(() => slice.value.findIndex((day) => day.date.getTime() === today.getTime()))

const bars = computed(() =>
  slice.value.map((day) => ({
    label: size.value === 7 ? d(day.date, 'initial') : day.date.getDay() === 1 ? d(day.date, 'week') : '',
    title: named(day.date),
    value: day.value,
  })),
)

let run = 0
let longest = 0
for (const day of calendar) {
  if (day.value === null) continue
  run = day.value ? run + 1 : 0
  longest = Math.max(longest, run)
}
const active = calendar.filter((day) => day.value).length
const best = heaviest(calendar)

const models = [
  { label: 'Opus', value: 48, color: 'var(--ramp-3)' },
  { label: 'Sonnet', value: 32, color: 'var(--ramp-2)' },
  { label: 'Haiku', value: 20, color: 'var(--ramp-1)' },
]

const clients = computed(() => [
  { label: t('client.cli'), value: 58, color: 'var(--chart-1)' },
  { label: t('client.ide'), value: 32, color: 'var(--chart-2)' },
  { label: t('client.desktop'), value: 10, color: 'var(--chart-3)' },
])

const figures = computed(() => {
  const sessions = Math.max(1, Math.round(total.value / 10.8))
  return [
    { label: t('term.sessions'), hint: t('hint.sessions'), icon: Layers, value: n(sessions, 'integer'), caption: t('report.rate', { n: n(total.value / sessions, 'integer') }) },
    { label: t('term.days'), hint: t('hint.days'), icon: CalendarCheck, value: n(slice.value.filter((day) => day.value).length, 'integer'), caption: t('report.window', { n: n(calendar.slice(-28).filter((day) => day.value).length, 'integer') }) },
    { label: t('term.tokens'), hint: t('hint.tokens'), icon: Coins, value: compact(total.value * 17200), caption: t('report.cached', { rate: n(0.7, 'percent') }) },
    { label: t('term.cost'), hint: t('hint.cost'), icon: CircleDollarSign, value: n(total.value * 0.1, 'currency'), caption: t('report.estimate') },
  ]
})

const records = computed(() => [
  { label: t('report.current'), icon: Flame, value: t('report.span', { n: run }), detail: '' },
  { label: t('report.longest'), icon: Award, value: t('report.span', { n: longest }), detail: '' },
  { label: t('report.best'), icon: Zap, value: turns(best.value ?? 0), detail: named(best.date) },
  { label: t('report.favorite'), icon: Sparkles, value: 'code-review', detail: t('report.share', { rate: n(0.42, 'percent') }) },
])

const projects = computed(() =>
  Object.entries({ 'tandem': 0.45, 'billing-api': 0.22, 'portal-web': 0.14, 'halo-soc2': 0.11, '(home)': 0.08 }).map(([label, value], index) => ({
    label,
    value,
    color: `var(--chart-${index + 1})`,
    detail: turns(Math.round(total.value * value)),
  })),
)

const kinds = useOptions('kind', ['skill', 'connector'] as const)
const kind = ref<'skill' | 'connector'>('skill')
const tops = {
  skill: { 'code-review': 0.42, 'test-writer': 0.27, 'tandem-find': 0.16, 'docx': 0.09, 'frontend-design': 0.06 },
  connector: { github: 0.52, clickup: 0.25, notion: 0.14, jira: 0.06, sentry: 0.03 },
}
const shares = computed(() => Object.entries(tops[kind.value]).map(([label, value]) => ({ label, value })))

const tools = Object.entries({ shell: [1240, 0.041], read: [986, 0.006], edit: [642, 0.019], web: [214, 0.012], mcp: [168, 0.071] }).map(([tool, [count = 0, failed = 0]]) => ({
  tool,
  count,
  failed,
}))

const sessions: Session[] = [
  { started: new Date('2026-12-01T10:12'), project: 'tandem', turns: 18, tokens: 264000, cost: 1.58 },
  { started: new Date('2026-12-01T09:05'), project: 'billing-api', turns: 23, tokens: 431000, cost: 5.16 },
  { started: new Date('2026-11-30T16:40'), project: 'billing-api', turns: 46, tokens: 812000, cost: 9.84 },
  { started: new Date('2026-11-30T09:40'), project: 'tandem', turns: 12, tokens: 196000, cost: 2.31 },
  { started: new Date('2026-11-27T10:22'), project: 'tandem', turns: 31, tokens: 540000, cost: 6.52 },
  { started: new Date('2026-11-26T16:40'), project: 'portal-web', turns: 22, tokens: 318000, cost: 1.91 },
  { started: new Date('2026-11-26T11:03'), project: 'halo-soc2', turns: 17, tokens: 264000, cost: 3.07 },
  { started: new Date('2026-11-25T15:48'), project: '(home)', turns: 6, tokens: 58000, cost: 0.42 },
]

function heading(date: Date) {
  const days = Math.round((today.getTime() - new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()) / 86_400_000)
  if (days === 0) return t('report.today')
  if (days === 1) return t('report.yesterday')
  return named(date)
}

const groups = computed(() => {
  const days = new Map<string, Session[]>()
  for (const session of sessions) days.set(session.started.toDateString(), [...(days.get(session.started.toDateString()) ?? []), session])
  return [...days.values()].map((items) => ({
    label: heading(items[0]!.started),
    summary: `${t('count.sessions', { n: n(items.length, 'integer') }, items.length)} · ${turns(items.reduce((sum, item) => sum + item.turns, 0))}`,
    items,
  }))
})
</script>

<template>
  <section class="overflow-hidden rounded-xl border bg-card">
    <div class="grid gap-8 p-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.35fr)]">
      <div class="flex min-w-0 flex-col gap-6">
        <div>
          <p class="flex items-center gap-2 text-foreground/80">
            {{ t(`range.${range}`) }}
            <span class="text-xs text-muted-foreground">{{ period }}</span>
          </p>
          <p class="mt-3 flex items-baseline gap-2">
            <span class="text-5xl leading-none font-semibold tracking-tight">{{ n(total, 'integer') }}</span>
            <span class="text-muted-foreground" :title="t('hint.turns')">{{ t('report.unit') }}</span>
          </p>
          <p class="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1">
            <span class="flex items-center gap-1 font-medium" :class="change >= 0 ? 'text-good' : 'text-bad'">
              <svg viewBox="0 0 10 8" class="size-2.5 fill-current" :class="{ 'rotate-180': change < 0 }" aria-hidden="true">
                <path d="M5 0 10 8H0z" />
              </svg>
              {{ n(change, 'delta') }}
            </span>
            <span class="text-muted-foreground">{{ t(`compare.${compare}`) }} · {{ t('report.daily', { n: n(average, 'integer') }) }}</span>
          </p>
          <p class="mt-2 text-muted-foreground">
            {{ t('report.peak', { day: named(peak.date), n: n(peak.value ?? 0, 'integer') }) }}
          </p>
        </div>
        <div class="mt-auto space-y-4">
          <div class="space-y-2">
            <p class="text-xs text-muted-foreground">
              {{ t('term.model') }}
            </p>
            <Split :items="models" />
          </div>
          <div class="space-y-2">
            <p class="text-xs text-muted-foreground">
              {{ t('report.clients') }}
            </p>
            <Split :items="clients" />
          </div>
        </div>
      </div>
      <div class="flex min-w-0 flex-col gap-4">
        <div class="flex justify-end">
          <Tag tone="orange">
            <Flame class="size-3.5" aria-hidden="true" />
            {{ t('report.streak', { n: run }) }}
          </Tag>
        </div>
        <Bars
          class="mt-auto"
          :data="bars"
          :format="turns"
          :average="average"
          :mark="t('report.average', { n: n(average, 'integer') })"
          :highlight="marker"
          :height="200"
        />
      </div>
    </div>
    <dl class="grid grid-cols-2 gap-px border-t bg-border lg:grid-cols-4">
      <div v-for="figure in figures" :key="figure.label" class="min-w-0 bg-card px-5 py-4">
        <dt class="flex items-center gap-2 text-foreground/80" :title="figure.hint">
          <component :is="figure.icon" class="size-4 shrink-0" aria-hidden="true" />
          {{ figure.label }}
        </dt>
        <dd class="mt-2 text-xl font-semibold tracking-tight">
          {{ figure.value }}
        </dd>
        <dd class="mt-1 truncate text-xs text-muted-foreground">
          {{ figure.caption }}
        </dd>
      </div>
    </dl>
  </section>

  <Board class="xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
    <Panel :title="t('report.calendar')">
      <Heatmap :days="calendar" :format="turns" :summary="t('report.yearly', { n: n(active, 'integer') })" />
    </Panel>
    <Panel :title="t('report.records')">
      <dl class="grid grid-cols-2 gap-3">
        <div v-for="record in records" :key="record.label" class="min-w-0 rounded-lg bg-muted/70 p-3.5">
          <dt class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <component :is="record.icon" class="size-3.5 shrink-0" aria-hidden="true" />
            {{ record.label }}
          </dt>
          <dd class="mt-1.5 truncate text-lg font-semibold tracking-tight">
            {{ record.value }}
          </dd>
          <dd v-if="record.detail" class="truncate text-xs text-muted-foreground">
            {{ record.detail }}
          </dd>
        </div>
      </dl>
    </Panel>
  </Board>

  <Board class="lg:grid-cols-3">
    <Panel :title="t('term.project')">
      <Donut class="my-auto" :items="projects" :total="n(total, 'integer')" :caption="t('report.unit')" />
    </Panel>
    <Panel :title="t('report.top')">
      <template #actions>
        <Segment v-model="kind" :options="kinds" :label="t('report.top')" />
      </template>
      <Treemap :items="shares" />
    </Panel>
    <Panel :title="t('term.categories')">
      <ul class="-my-2.5 divide-y">
        <li v-for="item in tools" :key="item.tool" class="flex items-center gap-3 py-2.5">
          <span class="min-w-0 flex-1 truncate">{{ t(`tool.${item.tool}`) }}</span>
          <span class="flex items-center gap-1 text-xs tabular-nums" :class="item.failed > 0.05 ? 'text-bad' : 'text-muted-foreground'">
            <CircleAlert v-if="item.failed > 0.05" class="size-3.5" aria-hidden="true" />
            {{ t('report.calls', { count: n(item.count, 'integer'), rate: n(item.failed, 'ratio') }) }}
          </span>
        </li>
      </ul>
    </Panel>
  </Board>

  <Panel :title="t('report.sessions')" flush>
    <section v-for="group in groups" :key="group.label">
      <h3 class="flex items-center justify-between gap-4 border-t bg-muted/50 px-5 py-2 text-xs">
        <span class="font-medium text-foreground/80">{{ group.label }}</span>
        <span class="text-muted-foreground tabular-nums">{{ group.summary }}</span>
      </h3>
      <ul class="divide-y border-t">
        <li v-for="session in group.items" :key="session.started.getTime()" class="flex items-center gap-3 px-5 py-3">
          <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
            <Folder class="size-4" />
          </span>
          <div class="min-w-0 flex-1">
            <p class="truncate font-medium">
              {{ session.project }}
            </p>
            <p class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
              {{ d(session.started, 'clock') }}
            </p>
          </div>
          <div class="shrink-0 text-right">
            <p class="font-medium tabular-nums">
              {{ turns(session.turns) }}
            </p>
            <p class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
              {{ t('count.tokens', { n: compact(session.tokens) }, session.tokens) }} · {{ n(session.cost, 'currency') }}
            </p>
          </div>
        </li>
      </ul>
    </section>
  </Panel>
</template>
