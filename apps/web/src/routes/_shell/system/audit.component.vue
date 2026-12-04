<script setup lang="ts">
import { Building2 } from '@lucide/vue'
import { midnight } from '@tandem/common'
import type { Bar } from '@tandem/components'
import { Bars, Board, Chart, ends, Page, palette, Panel, Picker, Strip } from '@tandem/components'
import { useFormats } from '@tandem/composables'
import { useGetSystemAuditSummary, useListSystemOrganizations } from '@tandem/queries/api'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Audits } from '../../../components'
import { useRegistry } from '../../../composables'
import { counted } from '../../../utils'

const route = getRouteApi('/_shell/system/audit')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })
const period = computed({ get: () => search.value.days, set: (days) => update({ days }) })

const { data: organizations } = useListSystemOrganizations(() => ({ limit: 200 }))
const listed = computed(() => organizations.value?.items ?? [])
const names = computed(() => new Map(listed.value.map((item) => [item.id, item.name])))
const options = computed(() => [{ value: '', label: t('audit.everywhere') }, ...listed.value.map((item) => ({ value: item.id, label: item.name }))])
const { t, d } = useI18n()
const formats = useFormats()
const registry = useRegistry()
const days = ref<'7' | '30' | '90'>('30')
const { data: summary } = useGetSystemAuditSummary(() => ({ days: Number(days.value) as 7 | 30 | 90 }))
const kinds = computed(() => {
  const counts = new Map<string, number>()
  for (const item of summary.value?.actions ?? []) {
    const resource = item.action.split('.').slice(0, 2).join('.')
    counts.set(resource, (counts.get(resource) ?? 0) + item.count)
  }
  const sorted = [...counts].sort((a, b) => b[1] - a[1])
  return sorted.map(([resource, value], index) => ({ label: registry.named(`resource.${resource.split('.').slice(1).join('.')}`, resource), value, color: palette[index % palette.length] }))
})
const named = (value: string) => {
  const parts = value.split('.')
  if (parts.length < 3) return value
  return `${registry.named(`resource.${parts.slice(1, -1).join('.')}`, parts.slice(1, -1).join('.'))} · ${registry.named(`action.${parts.at(-1)}`, parts.at(-1) ?? value)}`
}
const metrics = computed(() => {
  if (!summary.value) return []
  const { today, total, impersonations, actions } = summary.value
  const week = summary.value.days.slice(-7)
  const top = actions[0]
  return [
    {
      label: t('audit.today'),
      value: formats.integer(today),
      detail: today ? t('audit.lately') : t('audit.zero.today'),
      trend: { series: { key: 'today', label: t('audit.entries'), color: palette[0], mark: 'bar' as const, values: week.map((day) => day.count) }, titles: week.map((day) => d(midnight(day.date), 'date')), labels: ends(week.map((day) => d(midnight(day.date), 'week'))), format: formats.integer },
    },
    { label: t('audit.range'), value: formats.integer(total), parts: counted(kinds.value, formats.integer, t('ui.other'), 1), detail: total ? t('audit.average', { n: formats.decimal(total / Math.max(1, summary.value.days.length)) }) : t('audit.zero.range') },
    {
      label: t('audit.impersonations'),
      value: formats.integer(impersonations),
      hint: t('audit.marked'),
      detail: impersonations ? t('audit.posing') : t('audit.zero.impersonations'),
      ticks: { value: impersonations, total, labels: [t('audit.posed', { n: formats.integer(impersonations) }), t('audit.sum', { n: formats.integer(total) })] as [string, string] },
    },
    {
      label: t('audit.variety'),
      value: formats.integer(actions.length),
      detail: top ? t('audit.most', { name: named(top.action), n: formats.integer(top.count) }) : t('audit.zero.range'),
      ticks: { value: top?.count ?? 0, total, labels: [top ? named(top.action) : '—', t('audit.sum', { n: formats.integer(total) })] as [string, string] },
    },
  ]
})
const ranking = computed<Bar[]>(() =>
  (summary.value?.actions ?? []).slice(0, 6).map((item) => ({
    label: named(item.action),
    value: item.count,
    detail: formats.ratio(summary.value?.total ? item.count / summary.value.total : 0),
  })),
)
const trend = computed(() => [{ key: 'count', label: t('audit.entries'), color: palette[0], mark: 'bar' as const, values: (summary.value?.days ?? []).map((day) => day.count) }])
const labels = computed(() => (summary.value?.days ?? []).map((day) => d(midnight(day.date), 'week')))
const titles = computed(() => (summary.value?.days ?? []).map((day) => d(midnight(day.date), 'date')))
</script>

<template>
  <Page :title="t('shell.pages.system.audit')" :description="t('audit.records')">
    <Strip :items="metrics" />

    <Board class="items-stretch xl:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
      <Panel :title="t('audit.actions')" :description="t('audit.leading')" :message="ranking.length ? undefined : t('audit.quiet')">
        <Bars :items="ranking" :label="t('audit.entries')" :format="formats.integer" />
        <template v-if="summary" #footer>
          <span class="text-muted-foreground">{{ t('audit.types', { n: formats.integer(summary.actions.length) }) }}</span>
          <span class="ml-auto font-medium tabular-nums">{{ t('audit.sum', { n: formats.integer(summary.total) }) }}</span>
        </template>
      </Panel>
      <Panel :title="t('audit.daily')" :description="t('audit.perday')">
        <template #actions>
          <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="days" @update:model-value="(value) => value && (days = value as typeof days)">
            <ToggleGroupItem v-for="key in ['7', '30', '90'] as const" :key="key" :value="key">{{ t(`period.${{ 7: 'week', 30: 'month', 90: 'quarter' }[key]}`) }}</ToggleGroupItem>
          </ToggleGroup>
        </template>
        <Chart :labels="labels" :titles="titles" :series="trend" :partial="true" :format="formats.integer" :height="260" />
      </Panel>
    </Board>

    <Audits v-model:days="period" :organization="search.organization || undefined" :organizations="names">
      <Picker :model-value="search.organization" class="w-52" :options="options" :label="t('audit.organization')" :icon="Building2" @update:model-value="(organization) => update({ organization })" />
    </Audits>
  </Page>
</template>
