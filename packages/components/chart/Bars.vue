<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    data: Array<{ label: string; title: string; value: number | null }>
    format: (value: number) => string
    average?: number
    mark?: string
    highlight?: number
    height?: number
  }>(),
  { average: undefined, mark: undefined, highlight: -1, height: 160 },
)

const top = computed(() => Math.max(1, props.average ?? 0, ...props.data.map((item) => item.value ?? 0)))
const scale = (value: number) => `${(value / top.value) * 100}%`
</script>

<template>
  <TooltipProvider :delay-duration="0">
    <div class="flex flex-col gap-2">
      <div class="relative border-b" :style="{ height: `${height}px` }">
        <div v-if="average !== undefined" class="absolute inset-x-0 border-t border-dashed border-foreground/30" :style="{ bottom: scale(average) }" aria-hidden="true">
          <span class="absolute right-0 bottom-1 rounded bg-card px-1 text-[11px] text-muted-foreground tabular-nums">{{ mark }}</span>
        </div>
        <div class="flex h-full items-end gap-0.5">
          <template v-for="(item, index) in data" :key="index">
            <Tooltip v-if="item.value !== null">
              <TooltipTrigger as-child>
                <div
                  class="flex h-full flex-1 items-end justify-center rounded-sm outline-none hover:bg-foreground/4 focus-visible:ring-2 focus-visible:ring-ring/50"
                  tabindex="0"
                  role="img"
                  :aria-label="`${item.title} ${format(item.value)}`"
                >
                  <div class="relative flex h-full w-full max-w-6 items-end">
                    <div class="absolute inset-0 rounded-t-[4px] bg-foreground/6" />
                    <div class="relative w-full rounded-t-[4px] bg-primary" :style="{ height: scale(item.value) }" />
                  </div>
                </div>
              </TooltipTrigger>
              <TooltipContent class="space-y-0.5">
                <p class="font-semibold tabular-nums">
                  {{ format(item.value) }}
                </p>
                <p class="opacity-70">
                  {{ item.title }}
                </p>
              </TooltipContent>
            </Tooltip>
            <div v-else class="flex h-full flex-1 justify-center" aria-hidden="true">
              <div class="h-full w-full max-w-6 rounded-t-[4px] bg-foreground/6" />
            </div>
          </template>
        </div>
      </div>
      <div class="flex gap-0.5" aria-hidden="true">
        <span
          v-for="(item, index) in data"
          :key="index"
          class="flex-1 text-center text-[11px] whitespace-nowrap"
          :class="index === highlight ? 'font-semibold text-foreground' : item.value === null ? 'text-muted-foreground opacity-50' : 'text-muted-foreground'"
        >
          {{ item.label }}
        </span>
      </div>
    </div>
  </TooltipProvider>
</template>
