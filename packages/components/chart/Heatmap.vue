<script setup lang="ts">
import { Tooltip, TooltipContent } from '@tandem/shadcn/components/tooltip'
import { useElementSize } from '@vueuse/core'
import { scaleBand, scaleQuantize } from 'd3-scale'
import { computed, shallowRef, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { ramp } from './series'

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
    notes?: string[]
  }>(),
  { notes: () => [] },
)

const { t } = useI18n()

const frame = useTemplateRef<HTMLElement>('frame')
const { width } = useElementSize(frame)
const active = shallowRef<{ index: number; element: Element }>()

const gap = 3
const side = 34
const head = 18
const empty = 'var(--border)'
const across = computed(() => scaleBand<number>().domain(Array.from({ length: props.columns }, (_, index) => index)).range([side, Math.max(side, width.value)]).paddingInner(gap / Math.max(1, (width.value - side) / props.columns)))
const span = computed(() => Math.max(1, across.value.bandwidth()))
const tall = computed(() => Math.min(Math.max(span.value, 10), 28))
const top = computed(() => Math.max(1, ...props.values.map((value) => value ?? 0)))
const shade = computed(() => scaleQuantize<string>().domain([1, top.value]).range(ramp))
const cells = computed(() =>
  props.values.flatMap((value, index) => {
    if (value === null) return []
    const column = props.layout === 'column' ? Math.floor(index / props.rows) : index % props.columns
    const row = props.layout === 'column' ? index % props.rows : Math.floor(index / props.columns)
    return [{ index, value, x: across.value(column) ?? side, y: head + row * (tall.value + gap), fill: value ? shade.value(value) : empty }]
  }),
)
const height = computed(() => head + props.rows * tall.value + (props.rows - 1) * gap)
</script>

<template>
  <div class="relative space-y-3">
    <div ref="frame" class="min-w-0">
      <svg v-if="width" :width="width" :height="height" class="block" role="img" :aria-label="label">
        <g class="fill-muted-foreground text-[11px]">
          <template v-for="(text, row) in rowLabels" :key="`row${row}`">
            <text v-if="text" :x="side - 6" :y="head + row * (tall + gap) + tall / 2" text-anchor="end" dominant-baseline="middle">{{ text }}</text>
          </template>
          <template v-for="(text, column) in columnLabels" :key="`column${column}`">
            <text v-if="text" :x="across(column)" :y="11">{{ text }}</text>
          </template>
        </g>
        <rect
          v-for="cell in cells"
          :key="cell.index"
          :x="cell.x"
          :y="cell.y"
          :width="span"
          :height="tall"
          rx="2"
          :fill="cell.fill"
          :stroke="active?.index === cell.index ? 'var(--foreground)' : 'none'"
          stroke-opacity="0.5"
          @pointerenter="(event) => (active = { index: cell.index, element: event.currentTarget as Element })"
          @pointerleave="active = undefined"
        />
      </svg>
      <Tooltip :open="!!active">
        <TooltipContent v-if="active" :reference="active.element" side="top">
          {{ titles[active.index] }} · {{ label }} {{ format(values[active.index] ?? 0) }}
        </TooltipContent>
      </Tooltip>
    </div>
    <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-muted-foreground">
      <span v-for="line in notes" :key="line" class="tabular-nums">{{ line }}</span>
      <span class="ml-auto flex items-center gap-1" aria-hidden="true">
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
