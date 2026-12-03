<script setup lang="ts">
import type { Bar, Series } from '@tandem/components'
import type { Figure, Rank } from '@tandem/models/api'
import { Share2 } from '@lucide/vue'
import { bounds } from '@tandem/common'
import { Bars, Chart, Funnel, Heatmap, Metric, Page, palette, Panel } from '@tandem/components'
import { useCopy, useFormats } from '@tandem/composables'
import { code } from '@tandem/queries'
import { useGetOrgOverview } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Range } from '../../../components'
import { useFigures, useHours, useModels } from '../../../composables'
import { Project, Scope } from './-components'

const route = getRouteApi('/_shell/org/')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })
const rescope = (scope: string) => update(scope.startsWith('project:') ? { scope, project: '' } : { scope })

const { t, n } = useI18n()
const formats = useFormats()
const copy = useCopy()
const link = () => copy(window.location.href)

const { data: overview, error, isPlaceholderData } = useGetOrgOverview(
  () => ({ scope: search.value.scope || undefined, project: search.value.project || undefined, range: search.value.range }),
  { query: { placeholderData: keepPreviousData } },
)

const { tiles, figure, labels, titles, partial, label, hint, format, tick, series } = useFigures(overview)
const { mix, costs } = useModels(() => overview.value?.models)
const hours = useHours(overview)

const scope = computed(() => search.value.scope || overview.value?.scope || '')
const loading = computed(() => !overview.value && !error.value)
const failure = computed(() => (!overview.value && error.value ? t(`error.${code(error.value)}`) : undefined))
const message = (empty: boolean) => failure.value ?? (empty ? t('report.quiet') : undefined)

const seats = computed(() => formats.integer(overview.value?.funnel.seats))
const headline = computed(() =>
  (['users', 'new_users', 'active_rate', 'coverage', 'active_days_per_user', 'turns', 'tokens', 'cost', 'cost_per_user', 'cache_hit_rate'] as const).flatMap((name) => {
    const tile = tiles.value[name]
    if (!tile) return []
    return [name === 'active_rate' || name === 'coverage' ? { ...tile, detail: t('ui.seats', { n: seats.value }) } : tile]
  }),
)
const description = computed(() =>
  overview.value ? t('overview.description', { range: t(`range.${search.value.range}`), users: formats.integer(figure('users')?.value), turns: formats.integer(figure('turns')?.value) }) : undefined,
)

const steps = computed(() => {
  const funnel = overview.value?.funnel
  return funnel ? (['seats', 'bound', 'active', 'heavy'] as const).map((step) => ({ label: t(`funnel.${step}`), value: funnel[step] })) : []
})

const distribution = computed(() => {
  const buckets = overview.value?.distribution ?? []
  return {
    labels: buckets.map(bounds),
    titles: buckets.map((bucket) => t('report.bucket', { range: bounds(bucket) })),
    series: [{ key: 'headcount', label: t('overview.headcount'), color: palette[0], mark: 'bar', values: buckets.map((bucket) => bucket.count) }] satisfies Series[],
  }
})

const definitions: Array<{ names: [Figure['name'], ...Figure['name'][]]; mark: Series['mark'] }> = [
  { names: ['users', 'new_users'], mark: 'line' },
  { names: ['active_rate'], mark: 'line' },
  { names: ['coverage'], mark: 'line' },
  { names: ['turns'], mark: 'area' },
  { names: ['tokens'], mark: 'area' },
  { names: ['active_days_per_user'], mark: 'line' },
  { names: ['cost'], mark: 'area' },
  { names: ['cost_per_user'], mark: 'line' },
  { names: ['cache_hit_rate'], mark: 'line' },
]
const trends = computed(() =>
  definitions.map(({ names, mark }) => ({
    key: names[0],
    title: label(names[0]),
    description: hint(names[0]),
    format: format(names[0]),
    tick: tick(names[0]),
    series: names.flatMap((name, index) => {
      const item = figure(name)
      return item ? [series(name, item.series, palette[index], mark)] : []
    }),
  })),
)

const rank = (items: Rank[]): Bar[] =>
  items.map((item) => ({
    label: item.name,
    value: item.count,
    detail: `${item.previous ? n(item.count / item.previous - 1, 'delta') : t('overview.new')} · ${t('count.members', { n: formats.integer(item.people) }, item.people)}`,
  }))
const tops = computed(() => [
  { key: 'skills', title: t('overview.skills'), label: t('report.calls'), items: rank(overview.value?.skills ?? []) },
  { key: 'connectors', title: t('overview.connectors'), label: t('report.calls'), items: rank(overview.value?.connectors ?? []) },
  { key: 'folders', title: t('overview.folders'), label: label('turns'), items: rank(overview.value?.folders ?? []) },
])
</script>

<template>
  <Page :title="t('shell.pages.org.overview')" :description="description">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="link">
        <Share2 class="text-muted-foreground" />
        {{ t('ui.share') }}
      </Button>
    </template>

    <template #filters>
      <Scope :model-value="scope" @update:model-value="rescope" />
      <Project v-if="!scope.startsWith('project:')" :model-value="search.project" @update:model-value="(project) => update({ project })" />
      <Range :model-value="search.range" :span="overview?.range" @update:model-value="(range) => update({ range })" />
    </template>

    <div class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
      <div v-if="!failure" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
        <template v-if="overview">
          <Metric v-for="tile in headline" :key="tile.label" v-bind="tile" />
        </template>
        <template v-else>
          <Skeleton v-for="index in 10" :key="index" class="h-32 rounded-xl bg-foreground/6" />
        </template>
      </div>

      <div class="grid gap-4 lg:grid-cols-2">
        <Panel :title="t('overview.funnel')" :description="t('overview.adoption')" :loading="loading" :message="message(!steps[0]?.value)">
          <Funnel :steps="steps" :label="t('overview.headcount')" :format="formats.integer" class="my-auto" />
        </Panel>
        <Panel :title="t('overview.distribution')" :description="t('overview.spread')" :loading="loading" :message="message(!distribution.series[0]?.values.some(Boolean))">
          <Chart v-bind="distribution" :format="formats.integer" :height="180" />
        </Panel>
      </div>

      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Panel v-for="item in trends" :key="item.key" :title="item.title" :description="item.description" :loading="loading" :message="message(!item.series.length)">
          <Chart :labels="labels" :titles="titles" :series="item.series" :partial="partial" :format="item.format" :tick="item.tick" :height="150" />
        </Panel>
      </div>

      <div class="grid gap-4 lg:grid-cols-3">
        <Panel class="lg:col-span-2" :title="t('report.models')" :description="t('report.mix')" :loading="loading" :message="message(!mix.length)">
          <Chart :labels="labels" :titles="titles" :series="mix" :partial="partial" :format="formats.tokens" :height="220" />
        </Panel>
        <Panel :title="t('report.costs')" :description="t('report.pricing')" :loading="loading" :message="message(!costs.length)">
          <Bars :items="costs" :label="label('cost')" :format="formats.currency" />
        </Panel>
      </div>

      <Panel :title="t('report.hours')" :description="t('report.rhythm')" :loading="loading" :message="message(!hours.values.some(Boolean))">
        <Heatmap v-bind="hours" :format="formats.integer" />
      </Panel>

      <div class="grid gap-4 lg:grid-cols-3">
        <Panel v-for="top in tops" :key="top.key" :title="top.title" :description="t('overview.ranking')" :loading="loading" :message="message(!top.items.length)">
          <Bars :items="top.items" :label="top.label" :format="formats.integer" />
        </Panel>
      </div>
    </div>
  </Page>
</template>
