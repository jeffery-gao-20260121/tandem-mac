<script setup lang="ts">
import type { ChartConfig } from '@tandem/shadcn/components/chart'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@tandem/shadcn/components/chart'
import { VisStackedBar, VisStackedBarSelectors, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ramp } from './series'

type Row = { index: number; value: number; rest: number }
type Mark = { datum: Row; stackIndex: number }

const props = defineProps<{ steps: Array<{ label: string; value: number }>; label: string; format: (value: number) => string }>()

const { t, n } = useI18n()

const top = computed(() => Math.max(1, ...props.steps.map((step) => step.value)))
const rows = computed<Row[]>(() => props.steps.map((step, index) => ({ index, value: step.value, rest: top.value - step.value })))
const colors = computed(() => ramp.slice(Math.max(0, ramp.length - props.steps.length)))
const config = computed(() => ({ value: { label: props.label, color: colors.value.at(-1) } }) satisfies ChartConfig)
const flat = { top: 0, bottom: 0, left: 0, right: 0 }

const conversion = (index: number) => {
  const previous = props.steps[index - 1]?.value
  return previous ? n((props.steps[index]?.value ?? 0) / previous, 'ratio') : '—'
}

const x = (row: Row) => row.index
const render = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.steps[Number(index)]?.label ?? '', valueFormatter: props.format, indicator: 'line' }))
const triggers = computed(() => {
  const template = render.value
  return { [VisStackedBarSelectors.bar]: (mark: Mark) => (mark.stackIndex ? undefined : template?.({ value: mark.datum.value, index: mark.datum.index }, mark.datum.index)) }
})
</script>

<template>
  <div class="grid grid-cols-[auto_minmax(0,1fr)_auto_auto] items-center gap-x-4" :style="{ gridTemplateRows: `repeat(${steps.length}, 2.5rem)` }">
    <ChartContainer :config="config" class="col-start-2 row-span-full row-start-1 aspect-auto h-full">
      <VisXYContainer :data="rows" :x-domain="[0, top]" :y-domain="[-0.5, rows.length - 0.5]" y-direction="south" :margin="flat" :bleed="flat">
        <VisStackedBar
          :x="x"
          :y="[(row: Row) => row.value, (row: Row) => row.rest]"
          orientation="horizontal"
          :color="(row: Row, layer: number) => (layer ? 'var(--border)' : colors[row.index] ?? '')"
          :bar-width="20"
          :rounded-corners="4"
        />
        <ChartTooltip :triggers="triggers" />
      </VisXYContainer>
    </ChartContainer>
    <template v-for="(step, index) in steps" :key="step.label">
      <span class="col-start-1 truncate text-foreground/80" :style="{ gridRowStart: index + 1 }">{{ step.label }}</span>
      <span class="col-start-3 text-right text-base font-semibold tabular-nums" :style="{ gridRowStart: index + 1 }">{{ format(step.value) }}</span>
      <span class="col-start-4 min-w-24 text-right text-xs text-muted-foreground tabular-nums" :style="{ gridRowStart: index + 1 }">
        {{ index ? t('ui.conversion', { rate: conversion(index) }) : '' }}
      </span>
    </template>
  </div>
</template>
