<script setup lang="ts">
import type { Bar, Series, Trend } from '@tandem/components'
import type { Days, Measure } from './-components'
import { Building2, CircleAlert } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Bars, Breakdown, Chart, Delta, ends, Metric, Page, palette, Panel, Strip, Summary } from '@tandem/components'
import { useFormats, usePanel } from '@tandem/composables'
import { useGetSystemOverview, useListSystemOrganizations } from '@tandem/queries/api'
import { Alert, AlertDescription, AlertTitle } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'
import { keepPreviousData } from '@tanstack/vue-query'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useImpersonation } from '../../../composables'
import { useConsumption } from './-components'

const route = getRouteApi('/_shell/system/')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t, d } = useI18n()
const formats = useFormats()
const { impersonate } = useImpersonation()
const { kinds, label, hint, period, choices, change } = useConsumption()

const days = computed({
  get: () => String(search.value.days) as `${Days}`,
  set: (value) => navigate({ search: (previous) => ({ ...previous, days: Number(value) as Days }), replace: true }),
})

const params = () => ({ days: search.value.days })
const { data: overview, error, isPlaceholderData } = useGetSystemOverview(params, { query: { placeholderData: keepPreviousData } })
const { data: organizations } = useListSystemOrganizations(() => ({ days: search.value.days, sort: '-turns', limit: 5 }), { query: { placeholderData: keepPreviousData } })

const { loading, failure, message } = usePanel(overview, error)

const measures: Measure[] = ['turns', 'tokens', 'cost', 'users']

const labels = computed(() => (overview.value?.days ?? []).map((day) => d(midnight(day.date), 'week')))
const titles = computed(() => (overview.value?.days ?? []).map((day) => d(midnight(day.date), 'date')))
const values = (measure: Measure) => (overview.value?.days ?? []).map((day) => day[measure])
const series = (measure: Measure, color = palette[0], mark: Series['mark'] = 'line'): Series => ({ key: measure, label: label(measure), color, mark, values: values(measure) })

const counts = computed(() => {
  const value = overview.value
  if (!value) return []
  return [
    {
      label: t('platform.organizations.label'),
      hint: t('platform.organizations.hint'),
      value: formats.integer(value.organizations.active),
      detail: value.organizations.total > value.organizations.active ? t('platform.notes.disabled', { n: formats.integer(value.organizations.total - value.organizations.active) }) : t('platform.notes.enabled'),
      parts: [
        { label: t('state.active'), value: value.organizations.active, color: palette[0], detail: formats.integer(value.organizations.active) },
        { label: t('state.inactive'), value: value.organizations.total - value.organizations.active, color: 'var(--chart-muted)', detail: formats.integer(value.organizations.total - value.organizations.active) },
      ],
    },
    {
      label: t('platform.members.label'),
      hint: t('platform.members.hint'),
      value: formats.integer(value.members.active),
      detail: t('platform.notes.using', { n: formats.integer(value.usage.users), range: period(search.value.days) }),
      quota: { value: value.members.active, total: value.members.total, color: palette[2], labels: [t('platform.scale.active', { n: formats.integer(value.members.active) }), t('platform.scale.records', { n: formats.integer(value.members.total) })] as [string, string] },
    },
    {
      label: t('platform.holders.label'),
      hint: t('platform.holders.hint'),
      value: formats.integer(value.holders),
      detail: t('platform.notes.share', { rate: formats.ratio(value.members.active ? value.holders / value.members.active : 0) }),
      ticks: { value: value.holders, total: value.members.active, color: palette[3], labels: [t('platform.scale.holders', { n: formats.integer(value.holders) }), t('platform.scale.members', { n: formats.integer(value.members.active) })] as [string, string] },
    },
  ]
})

const tiles = computed(() => {
  const value = overview.value
  if (!value) return []
  return (['users', 'turns', 'tokens', 'cost'] as Measure[]).map((measure, index) => ({
    label: label(measure),
    hint: hint(measure),
    value: kinds[measure].format(value.usage[measure]),
    change: change(measure, value.usage, value.previous),
    detail: t('ui.previous', { value: kinds[measure].format(value.previous[measure]) }),
    trend: { series: series(measure, palette[index], index % 2 ? 'bar' : 'area'), titles: titles.value, format: kinds[measure].format, partial: true, labels: ends(labels.value) } satisfies Trend,
  }))
})

const measure = ref<Measure>('turns')
const options = computed(() => measures.map((value) => ({ value, label: label(value) })))
const trend = computed(() => [series(measure.value, palette[measures.indexOf(measure.value)], measure.value === 'users' ? 'line' : 'area')])

const ranked = computed(() => (organizations.value?.items ?? []).filter((organization) => organization.usage.turns > 0))
const leaders = computed<Bar[]>(() =>
  ranked.value
    .map((organization) => ({
      id: organization.id,
      label: organization.name,
      value: organization.usage.turns,
      detail: `${t('count.members', { n: formats.integer(organization.usage.users) }, organization.usage.users)} · ${formats.ratio(share(organization.usage.turns, overview.value?.usage.turns ?? 0))}`,
      change: change('turns', organization.usage, organization.previous),
    })),
)

const mix = computed<Bar[]>(() =>
  (overview.value?.models ?? []).map((item) => ({
    label: item.model,
    value: item.tokens,
    detail: item.unpriced ? `${formats.currency(item.cost)} · ${t('platform.unpriced')}` : formats.currency(item.cost),
  })),
)

const share = (part: number, whole: number) => (whole ? part / whole : 0)

const spotlight = computed(() => {
  const top = ranked.value[0]
  if (!top || ranked.value.length > 2) return []
  return measures.map((measure) => ({ label: label(measure), value: kinds[measure].format(top.usage[measure]), change: change(measure, top.usage, top.previous) }))
})
const standings = computed(() => {
  const value = overview.value
  if (!value) return []
  const turns = ranked.value.reduce((sum, organization) => sum + organization.usage.turns, 0)
  return [
    { label: t('platform.summary.turns'), value: formats.integer(value.usage.turns) },
    { label: label('users'), value: formats.integer(value.usage.users) },
    { label: t('platform.summary.share', { n: ranked.value.length }), value: formats.ratio(share(turns, value.usage.turns)) },
  ]
})
const totals = computed(() => {
  const value = overview.value
  if (!value) return []
  return [
    { label: label('tokens'), value: formats.tokens(value.usage.tokens) },
    { label: label('cost'), value: formats.currency(value.usage.cost) },
    { label: t('platform.summary.models'), value: formats.integer(value.models.length) },
    ...(value.unpriced ? [{ label: t('platform.unpriced'), value: formats.integer(value.unpriced) }] : []),
  ]
})

const description = computed(() =>
  overview.value
    ? t('platform.description', { range: period(search.value.days), users: formats.integer(overview.value.usage.users), turns: formats.integer(overview.value.usage.turns) })
    : undefined,
)
</script>

<template>
  <Page :title="t('shell.pages.system.overview')" :description="description">
    <template #filters>
      <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="days" :aria-label="t('platform.days')" @update:model-value="(value) => value && (days = value as typeof days)">
        <ToggleGroupItem v-for="option in choices" :key="option.value" :value="option.value">
          {{ option.label }}
        </ToggleGroupItem>
      </ToggleGroup>
    </template>

    <div class="flex flex-col gap-4 transition-opacity" :class="{ 'opacity-60': isPlaceholderData }">
      <Alert v-if="overview?.unpriced" variant="warning" class="px-5 py-4">
        <CircleAlert />
        <AlertTitle>{{ t('prices.missing', overview.unpriced) }}</AlertTitle>
        <AlertDescription>
          <Button variant="outline" size="xs" as-child>
            <Link to="/system/prices">{{ t('prices.fill') }}</Link>
          </Button>
        </AlertDescription>
      </Alert>

      <template v-if="!failure">
        <Strip v-if="overview" :items="counts" />
        <Skeleton v-else class="h-24 rounded-xl bg-foreground/5" />
        <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <template v-if="overview">
            <Metric v-for="tile in tiles" :key="tile.label" v-bind="tile" />
          </template>
          <template v-else>
            <Skeleton v-for="index in 4" :key="index" class="h-32 rounded-xl bg-foreground/5" />
          </template>
        </div>
      </template>

      <Panel :title="t('platform.trend')" :description="t('platform.daily')" :loading="loading" :message="message(!values(measure).some(Boolean))">
        <template #actions>
          <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="measure" :aria-label="t('platform.measure')" @update:model-value="(value) => value && (measure = value as typeof measure)">
            <ToggleGroupItem v-for="option in options" :key="option.value" :value="option.value">
              {{ option.label }}
            </ToggleGroupItem>
          </ToggleGroup>
        </template>
        <Chart :labels="labels" :titles="titles" :series="trend" :partial="true" :format="kinds[measure].format" :tick="kinds[measure].tick" :height="240" />
      </Panel>

      <div class="grid gap-4 xl:grid-cols-2">
        <Panel :title="t('platform.leaders')" :description="t('platform.ranking')" :loading="loading" :message="message(!leaders.length)">
          <template #actions>
            <Button variant="link" size="xs" class="h-auto px-0 font-normal" as-child>
              <Link to="/system/organizations" :search="{ days: search.days }">{{ t('platform.all') }}</Link>
            </Button>
          </template>
          <Bars :items="leaders" :label="label('turns')" :format="formats.integer" :icon="Building2">
            <template #actions="{ item }">
              <Button size="xs" variant="outline" @click="item.id && impersonate({ organization: item.id })">
                {{ t('organizations.enter') }}
              </Button>
            </template>
          </Bars>
          <dl v-if="spotlight.length" class="grid grid-cols-2 gap-px overflow-hidden rounded-lg bg-border sm:grid-cols-4">
            <div v-for="item in spotlight" :key="item.label" class="flex flex-col gap-1 bg-muted/50 px-3 py-2.5">
              <dt class="truncate text-xs text-muted-foreground">
                {{ item.label }}
              </dt>
              <dd class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                <span class="text-base font-semibold tabular-nums">{{ item.value }}</span>
                <Delta v-if="item.change" :change="item.change" />
              </dd>
            </div>
          </dl>
          <template #footer>
            <Summary :items="standings" />
          </template>
        </Panel>

        <Panel :title="t('platform.models')" :description="t('platform.mix')" :loading="loading" :message="message(!mix.length)" lazy>
          <Breakdown :items="mix" :label="label('tokens')" :format="formats.tokens" />
          <template #footer>
            <Summary :items="totals" />
          </template>
        </Panel>
      </div>
    </div>
  </Page>
</template>
