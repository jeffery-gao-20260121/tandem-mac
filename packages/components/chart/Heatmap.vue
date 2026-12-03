<script setup lang="ts">
import type { ChartConfig } from '@tandem/shadcn/components/chart'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@tandem/shadcn/components/chart'
import { VisHeatmap, VisHeatmapSelectors, VisSingleContainer } from '@unovis/vue'
import { useElementSize } from '@vueuse/core'
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { ramp } from './series'

type Cell = { index: number; value: number | null }
type Mark = { datum: Cell }

const props = withDefaults(
  defineProps<{
    values: Array<number | null>
    rows: number
    columns: number
    layout: 'column' | 'row'
    rowLabels: string[]
    columnLabels: string[]
    titles: string[]
    label: string
    format: (value: number) => string
    caption?: string
  }>(),
  { caption: undefined },
)

const { t } = useI18n()

const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)

const empty = 'var(--vis-heatmap-cell-fill-color)'
const gap = 3
const cells = computed<Cell[]>(() => props.values.map((value, index) => ({ index, value })))
const top = computed(() => Math.max(1, ...props.values.map((value) => value ?? 0)))
const size = computed<[number, number]>(() => {
  const span = Math.min(48, Math.max(6, Math.floor((width.value - 36 - (props.columns - 1) * gap) / props.columns)))
  return [span, Math.min(span, 28)]
})
const config = computed(() => ({ value: { label: props.label, color: ramp[3] } }) satisfies ChartConfig)

const value = (cell: Cell) => cell.value
const color = (cell: Cell) => (cell.value === null ? 'transparent' : cell.value === 0 ? empty : undefined)
const render = computed(() => componentToString(config.value, ChartTooltipContent, { labelFormatter: (index: number | Date) => props.titles[Number(index)] ?? '', valueFormatter: props.format, indicator: 'line' }))
const triggers = computed(() => {
  const template = render.value
  return { [VisHeatmapSelectors.cell]: (mark: Mark) => (mark.datum.value === null ? undefined : template?.({ value: mark.datum.value, index: mark.datum.index }, mark.datum.index)) }
})
</script>

<template>
  <div class="space-y-3">
    <div ref="frame" class="min-w-0">
      <ChartContainer v-if="width" :config="config" class="aspect-auto h-auto [&_path:hover]:stroke-foreground/50 [&_path:hover]:stroke-1">
        <VisSingleContainer :data="cells" sizing="extend">
          <VisHeatmap
            :value="value"
            :color="color"
            :color-range="ramp"
            :color-domain="[1, top]"
            :num-rows="rows"
            :num-columns="columns"
            :layout="layout"
            :cell-size="size"
            :cell-padding="gap"
            :cell-corner-radius="2"
            :row-label="(row: number) => rowLabels[row] || undefined"
            :column-label="(column: number) => columnLabels[column] || undefined"
          />
          <ChartTooltip :triggers="triggers" />
        </VisSingleContainer>
      </ChartContainer>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs text-muted-foreground">
      <span class="tabular-nums">{{ caption }}</span>
      <span class="flex items-center gap-1" aria-hidden="true">
        {{ t('ui.less') }}
        <span class="size-2.5 rounded-[2px]" :style="{ background: empty }" />
        <span v-for="step in ramp" :key="step" class="size-2.5 rounded-[2px]" :style="{ background: step }" />
        {{ t('ui.more') }}
      </span>
    </div>
    <table class="sr-only">
      <tbody>
        <tr v-for="(title, index) in titles" :key="index">
          <th scope="row">
            {{ title }}
          </th>
          <td>{{ values[index] === null || values[index] === undefined ? '—' : format(values[index]) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
