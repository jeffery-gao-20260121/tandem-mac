<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@tandem/shadcn/components/chart'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@tandem/shadcn/components/chart'
import { VisStackedBar, VisStackedBarSelectors, VisXYContainer } from '@unovis/vue'
import { computed } from 'vue'
import { palette } from './series'

type Row = { index: number; value: number | null }
type Mark = { datum: Row }

const props = defineProps<{ items: Bar[]; label: string; format: (value: number) => string }>()

const rows = computed<Row[]>(() => props.items.map((item, index) => ({ index, value: item.value })))
const top = computed(() => Math.max(0, ...props.items.map((item) => item.value ?? 0)) || 1)
const config = computed(() => ({ value: { label: props.label, color: palette[0] } }) satisfies ChartConfig)
const flat = { top: 0, bottom: 0, left: 0, right: 0 }

const x = (row: Row) => row.index
const y = (row: Row) => row.value ?? undefined
const tint = (row: Row) => `color-mix(in oklab, ${props.items[row.index]?.color ?? palette[0]} 18%, var(--card))`
const render = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.items[Number(index)]?.label ?? '', valueFormatter: props.format, indicator: 'line' }))
const triggers = computed(() => {
  const template = render.value
  return { [VisStackedBarSelectors.bar]: (mark: Mark) => template?.({ value: mark.datum.value, index: mark.datum.index }, mark.datum.index) }
})
</script>

<template>
  <div class="relative">
    <ChartContainer :config="config" class="absolute inset-0 aspect-auto [&_path]:transition-[filter] [&_path:hover]:brightness-95">
      <VisXYContainer :data="rows" :x-domain="[0, top]" :y-domain="[-0.5, rows.length - 0.5]" y-direction="south" :margin="flat" :bleed="flat">
        <VisStackedBar :x="x" :y="y" orientation="horizontal" :color="tint" :bar-width="24" :rounded-corners="4" />
        <ChartTooltip :triggers="triggers" />
      </VisXYContainer>
    </ChartContainer>
    <ol class="pointer-events-none relative">
      <li v-for="item in items" :key="item.label" class="flex h-8 items-center gap-3 px-2.5">
        <span v-if="item.color" class="size-2 shrink-0 rounded-[2px]" :style="{ background: item.color }" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
        <span v-if="item.detail" class="shrink-0 text-xs text-muted-foreground tabular-nums">{{ item.detail }}</span>
        <span class="min-w-12 shrink-0 text-right font-medium tabular-nums">{{ item.value === null ? '—' : format(item.value) }}</span>
      </li>
    </ol>
  </div>
</template>
