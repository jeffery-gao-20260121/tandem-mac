<script setup lang="ts">
import type { Bar } from './series'
import type { ChartConfig } from '@tandem/shadcn/components/chart'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@tandem/shadcn/components/chart'
import { VisDonut, VisDonutSelectors, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Delta from './Delta.vue'
import { muted, palette } from './series'
import Split from './Split.vue'

type Part = Bar & { index: number; color: string; share: number }
type Mark = { data: Part }

const props = defineProps<{ items: Bar[]; label: string; format: (value: number) => string }>()

const { n } = useI18n()

const total = computed(() => props.items.reduce((sum, item) => sum + (item.value ?? 0), 0))
const parts = computed<Part[]>(() => props.items.map((item, index) => ({ ...item, index, color: item.color ?? palette[index] ?? muted, share: total.value ? (item.value ?? 0) / total.value : 0 })))
const round = computed(() => parts.value.length >= 2 && parts.value.length <= 5)
const config = computed(() => Object.fromEntries(parts.value.map((part) => [`part${part.index}`, { label: part.label, color: part.color }])) satisfies ChartConfig)

const value = (part: Part) => part.value ?? 0
const color = (part: Part) => part.color
const render = computed(() => componentToString(config.value, ChartTooltipContent, { hideLabel: true, valueFormatter: props.format, indicator: 'dot' }))
const triggers = computed(() => {
  const template = render.value
  return { [VisDonutSelectors.segment]: (mark: Mark) => template?.({ [`part${mark.data.index}`]: mark.data.value }, mark.data.index) }
})
</script>

<template>
  <div class="flex min-w-0 flex-wrap items-center gap-x-8 gap-y-4">
    <ChartContainer v-if="round" :config="config" class="aspect-square h-36 w-36 shrink-0">
      <VisSingleContainer :data="parts" :height="144">
        <VisDonut :value="value" :color="color" :arc-width="20" :pad-angle="0.02" :corner-radius="4" :central-label="format(total)" :central-sub-label="label" :show-background="false" />
        <ChartTooltip :triggers="triggers" />
      </VisSingleContainer>
    </ChartContainer>
    <div class="flex min-w-0 flex-1 basis-64 flex-col gap-3" :class="{ 'max-w-[380px]': round }">
      <Split v-if="!round" :parts="parts" :format="format" :height="12" />
      <ol class="grid grid-cols-[auto_minmax(0,1fr)_auto_auto] items-center gap-x-3 gap-y-2" :aria-label="label">
        <li v-for="part in parts" :key="part.label" class="col-span-4 grid grid-cols-subgrid items-center">
          <span class="size-2.5 rounded-[3px]" :style="{ background: part.color }" aria-hidden="true" />
          <span class="min-w-0">
            <span class="block truncate">{{ part.label }}</span>
            <span v-if="part.detail" class="block truncate text-xs text-muted-foreground tabular-nums">{{ part.detail }}</span>
          </span>
          <span class="flex items-center justify-end gap-1.5 font-medium tabular-nums">
            <Delta v-if="part.change" :change="part.change" />
            {{ part.value === null ? '—' : format(part.value) }}
          </span>
          <span class="text-right text-xs whitespace-nowrap text-muted-foreground tabular-nums">{{ n(part.share, 'ratio') }}</span>
        </li>
      </ol>
    </div>
  </div>
</template>
