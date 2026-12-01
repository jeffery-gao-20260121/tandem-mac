<script setup lang="ts">
import {
  ArrowDownToLine,
  ArrowUpFromLine,
  BadgeCheck,
  BellOff,
  CircleDollarSign,
  CirclePause,
  Contact,
  Database,
  Download,
  Feather,
  Folder,
  Gauge,
  Gem,
  Leaf,
  MessagesSquare,
  PlugZap,
  Share2,
  UserRoundCheck,
  UserRoundX,
  Users,
} from '@lucide/vue'
import { Board, Chart, Choice, Columns, Level, Meter, Metric, Page, Panel } from '@tandem/components'
import { useCopy, useOptions } from '@tandem/composables'
import { compact } from '@tandem/i18n'
import { Compare, Span } from '@tandem/models'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import Range from '../../../components/Range.vue'
import Scope from '../../../components/Scope.vue'

const route = getRouteApi('/_shell/org/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, n, d } = useI18n()
const copy = useCopy()
const share = () => copy(window.location.href)

const types = useOptions('account', ['team', 'api'])
const accounts = computed(() => [{ value: 'all', label: t('overview.accounts') }, ...types.value])
const compares = useOptions('compare', Compare.options)

const metrics = computed(() => {
  const basis = t(`compare.${search.value.compare}`)
  return [
    {
      label: t('term.active'),
      icon: UserRoundCheck,
      value: n(24, 'integer'),
      hint: t('hint.users'),
      change: { text: n(3, 'signed'), up: true, good: true, basis },
      rows: [
        { label: t('sample.namespaces.rd'), value: n(8, 'integer'), icon: Folder },
        { label: t('sample.namespaces.ops'), value: n(4, 'integer'), icon: Folder },
        { label: t('sample.namespaces.success'), value: n(4, 'integer'), icon: Folder },
      ],
    },
    {
      label: t('term.rate'),
      icon: Gauge,
      value: n(0.8, 'percent'),
      hint: t('hint.rate'),
      change: { text: n(0.1, 'delta'), up: true, good: true, basis },
      rows: [
        { label: t('members.active'), value: n(31, 'integer'), icon: Contact },
        { label: t('overview.claude'), value: n(30, 'integer'), icon: BadgeCheck },
        { label: t('term.active'), value: n(24, 'integer'), icon: Users },
      ],
    },
    {
      label: t('term.idle'),
      icon: UserRoundX,
      value: n(6, 'integer'),
      hint: t('hint.idle'),
      change: { text: n(-2, 'signed'), up: false, good: true, basis },
      rows: [
        { label: t('status.missing'), value: n(3, 'integer'), icon: PlugZap },
        { label: t('status.idle'), value: n(3, 'integer'), icon: CirclePause },
        { label: t('status.silent'), value: n(2, 'integer'), icon: BellOff },
      ],
    },
    {
      label: t('term.weekly'),
      icon: MessagesSquare,
      value: n(3842, 'integer'),
      hint: t('hint.turns'),
      change: { text: n(0.124, 'delta'), up: true, good: true, basis },
      rows: [
        { label: 'Opus', value: n(1790, 'integer'), icon: Gem },
        { label: 'Sonnet', value: n(1236, 'integer'), icon: Feather },
        { label: 'Haiku', value: n(816, 'integer'), icon: Leaf },
      ],
    },
    {
      label: t('term.spend'),
      icon: CircleDollarSign,
      value: n(425.6, 'currency'),
      hint: t('hint.cost'),
      change: { text: n(0.081, 'delta'), up: true, good: false, basis },
      rows: [
        { label: t('term.input'), value: n(98.2, 'currency'), icon: ArrowDownToLine },
        { label: t('term.output'), value: n(262.1, 'currency'), icon: ArrowUpFromLine },
        { label: t('term.cache'), value: n(65.3, 'currency'), icon: Database },
      ],
    },
  ]
})

const spans = useOptions('span', Span.options)
const keys = ['users', 'tokens'] as const
const measures = useOptions('term', keys)
const shown = reactive<{ span: Span; measure: (typeof keys)[number] }>({ span: 'recent', measure: 'users' })

const weeks = computed(() =>
  [
    { opus: 900, sonnet: 820, haiku: 540 },
    { opus: 1250, sonnet: 700, haiku: 430 },
    { opus: 860, sonnet: 1080, haiku: 660 },
    { opus: 1420, sonnet: 760, haiku: 380 },
    { opus: 1010, sonnet: 1200, haiku: 680 },
    { opus: 1700, sonnet: 880, haiku: 540 },
    { opus: 1180, sonnet: 1370, haiku: 870 },
    { opus: 1790, sonnet: 1236, haiku: 816 },
  ].map((week, index) => ({ week: d(new Date(2026, 9, 12 + index * 7), 'week'), ...week })),
)

const days = computed(() =>
  [
    [15, 6.8], [18, 7.6], [13, 6.0], [17, 8.1], [12, 5.9], [8, 3.1], [7, 2.6],
    [16, 7.4], [18, 8.3], [15, 6.8], [17, 8.8], [14, 6.5], [9, 3.4], [7, 2.8],
    [17, 8.1], [19, 8.9], [16, 7.4], [18, 9.3], [15, 7.0], [8, 3.2], [8, 3.0],
    [16, 7.7], [18, 8.6], [17, 7.9], [19, 9.0], [14, 6.8], [9, 3.6], [7, 2.9],
    [18, 9.1], [20, 9.9], [18, 8.7], [21, 10.6], [16, 8.0], [10, 3.9], [8, 3.3],
    [19, 9.7], [21, 10.8], [19, 9.6], [22, 11.4], [17, 8.8], [9, 3.8], [9, 3.5],
    [20, 10.5], [22, 11.6], [20, 10.4], [23, 12.3], [18, 9.6], [11, 4.3], [9, 3.8],
    [22, 12.2], [24, 13.0],
  ].map(([users = 0, tokens = 0], index) => {
    const date = new Date(2026, 9, 12 + index)
    return { date: d(date, 'week'), day: d(date, 'day'), users, tokens: tokens * 1000000 }
  }),
)

const models = computed(() => [
  { key: 'opus', label: 'Opus', color: 'var(--ramp-3)', total: n(1790, 'integer') },
  { key: 'sonnet', label: 'Sonnet', color: 'var(--ramp-2)', total: n(1236, 'integer') },
  { key: 'haiku', label: 'Haiku', color: 'var(--ramp-1)', total: n(816, 'integer') },
])

const formats = { users: (value: number) => n(value, 'integer'), tokens: compact }

const skills = computed(() =>
  Object.entries({ 'code-review': 0.31, 'test-writer': 0.2, 'sql-helper': 0.17, 'docx': 0.13 }).map(([label, value], index) => ({
    label,
    value,
    color: `var(--chart-${index + 1})`,
  })),
)

const connectors = computed(() => Object.entries({ github: 0.36, clickup: 0.23, notion: 0.16, microsoft365: 0.14 }).map(([label, value]) => ({ label, value })))
</script>

<template>
  <Page :title="t('shell.pages.overview')" :description="t('overview.description', { users: n(24, 'integer'), turns: n(3842, 'integer') })">
    <template #actions>
      <Range :model-value="search.range" @update:model-value="(range) => update({ range })" />
      <Scope :model-value="search.namespace" @update:model-value="(namespace) => update({ namespace })" />
      <Choice :model-value="search.account" :options="accounts" :label="t('term.account')" @update:model-value="(account) => update({ account })" />
      <Choice :model-value="search.compare" :options="compares" :label="t('term.compare')" fixed @update:model-value="(compare) => update({ compare })" />
      <Button variant="outline" size="sm" class="font-normal" @click="share">
        <Share2 class="text-muted-foreground" />
        {{ t('ui.share') }}
      </Button>
      <Button size="sm">
        <Download />
        {{ t('ui.export') }}
      </Button>
    </template>

    <Board class="sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </Board>

    <Board class="items-start xl:grid-cols-[1.55fr_1fr]">
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('overview.turns')">
          <template #actions>
            <Choice v-model="shown.span" :options="spans" :label="t('term.span')" />
          </template>
          <Columns
            :data="weeks"
            x="week"
            :series="models"
            :format="(value: number) => n(value, 'integer')"
            :highlight="weeks.length - 1"
            :height="180"
          />
        </Panel>
        <Panel :title="t('overview.trend')">
          <template #actions>
            <Choice v-model="shown.measure" :options="measures" :label="t('term.measure')" />
          </template>
          <Chart
            :data="days"
            x="date"
            tip="day"
            :series="[{ key: shown.measure, label: t(`term.${shown.measure}`), color: 'var(--chart-1)' }]"
            :format="formats[shown.measure]"
            :step="7"
            :height="200"
          />
        </Panel>
      </div>
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('overview.skills')">
          <Meter :items="skills" />
        </Panel>
        <Panel :title="t('overview.connectors')">
          <Level :items="connectors" />
        </Panel>
      </div>
    </Board>
  </Page>
</template>
