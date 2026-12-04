<script setup lang="ts">
import { Tooltip, TooltipContent } from '@tandem/shadcn/components/tooltip'
import { useElementSize } from '@vueuse/core'
import { scaleLinear } from 'd3-scale'
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { ramp } from './series'

const props = defineProps<{ steps: Array<{ label: string; value: number }>; label: string; format: (value: number) => string }>()

const { t, n } = useI18n()

const track = shallowRef<HTMLElement>()
const { width } = useElementSize(track)
const active = shallowRef<{ index: number; element: Element }>()

const tall = 20
const top = computed(() => Math.max(1, ...props.steps.map((step) => step.value)))
const x = computed(() => scaleLinear().domain([0, top.value]).range([0, width.value]))
const colors = computed(() => ramp.slice(Math.max(0, ramp.length - props.steps.length)))

const conversion = (index: number) => {
  const previous = props.steps[index - 1]?.value
  return previous ? n((props.steps[index]?.value ?? 0) / previous, 'ratio') : '—'
}
</script>

<template>
  <div class="grid grid-cols-[auto_minmax(0,1fr)_auto_auto] items-center gap-x-4 gap-y-3">
    <template v-for="(step, index) in steps" :key="step.label">
      <span class="truncate text-foreground/80">{{ step.label }}</span>
      <div :ref="(element) => index || (track = element as HTMLElement)" class="min-w-0">
        <svg v-if="width" :width="width" :height="tall" class="block" role="img" :aria-label="`${step.label} ${format(step.value)}`">
          <rect :width="width" :height="tall" rx="5" fill="var(--muted)" />
          <rect
            :width="Math.max(step.value ? 6 : 0, x(step.value))"
            :height="tall"
            rx="5"
            :fill="colors[index]"
            @pointerenter="(event) => (active = { index, element: event.currentTarget as Element })"
            @pointerleave="active = undefined"
          />
        </svg>
      </div>
      <span class="text-right text-base font-semibold tabular-nums">{{ format(step.value) }}</span>
      <span class="min-w-24 text-right text-xs text-muted-foreground tabular-nums">{{ index ? t('ui.conversion', { rate: conversion(index) }) : '' }}</span>
    </template>
    <Tooltip :open="!!active">
      <TooltipContent v-if="active" :reference="active.element" side="top">
        {{ steps[active.index]?.label }} · {{ format(steps[active.index]?.value ?? 0) }}
      </TooltipContent>
    </Tooltip>
  </div>
</template>
