<script setup lang="ts">
import type { Trend } from './series'
import type { ChartConfig } from '@tandem/shadcn/components/chart'
import { ChartContainer, ChartCrosshair, ChartTooltip, ChartTooltipContent, componentToString } from '@tandem/shadcn/components/chart'
import { VisLine, VisScatter, VisStackedBar, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'
import { muted } from './series'

type Row = { index: number; value: number | null }

const props = withDefaults(defineProps<Trend & { height?: number }>(), { partial: false, height: 32 })

const rows = computed<Row[]>(() => props.series.values.map((value, index) => ({ index, value })))
const last = computed(() => rows.value.length - 1)
const domain = computed<[number, number]>(() => {
  const values = props.series.values.filter((value) => value !== null)
  const high = Math.max(0, ...values)
  if (props.series.mark === 'bar') return [0, high || 1]
  const low = Math.min(...values, high)
  const pad = (high - low) * 0.15 || Math.abs(high) * 0.1 || 1
  return [low - pad, high + pad]
})
const config = computed(() => ({ value: { label: props.series.label, color: props.series.color } }) satisfies ChartConfig)

const x = (row: Row) => row.index
const value = (row: Row) => row.value ?? undefined
const solid = (row: Row) => (props.partial && row.index === last.value ? undefined : value(row))
const dashed = (row: Row) => (row.index >= last.value - 1 ? value(row) : undefined)
const end = (row: Row) => (row.index === last.value ? value(row) : undefined)
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.titles[Number(index)] ?? '', valueFormatter: props.format, indicator: 'line' }))
</script>

<template>
  <ChartContainer :config="config" :cursor="series.mark !== 'bar'" class="aspect-auto h-auto">
    <VisXYContainer :data="rows" :height="height" :y-domain="domain" :margin="{ top: 4, bottom: 4, left: 4, right: 4 }">
      <VisStackedBar v-if="series.mark === 'bar'" :x="x" :y="value" :color="series.color" :rounded-corners="1" :bar-padding="0.25" />
      <template v-else>
        <VisLine :x="x" :y="solid" :color="muted" :line-width="1.5" />
        <VisLine v-if="partial" :x="x" :y="dashed" :color="muted" :line-width="1.5" :line-dash-array="[3, 3]" />
        <VisScatter :x="x" :y="end" :color="series.color" :size="8" stroke-color="var(--card)" :stroke-width="1.5" />
      </template>
      <ChartTooltip />
      <ChartCrosshair :template="tooltip" :x="x" :y="series.mark === 'bar' ? [] : [value]" :color="() => series.color" />
    </VisXYContainer>
  </ChartContainer>
</template>
