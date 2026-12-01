<script setup lang="ts">
import type { Axis } from '@tandem/models'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { useI18n } from 'vue-i18n'

type Datum = Record<string, string | number>

const props = withDefaults(
  defineProps<{
    data: Datum[]
    x: string
    series: Array<Axis & { color: string; total?: string }>
    format?: (value: number) => string
    height?: number
    highlight?: number
  }>(),
  { format: (value: number) => String(value), height: 200, highlight: -1 },
)

const { n } = useI18n()

const scale = [1, 0.75, 0.5, 0.25, 0]
const read = (datum: Datum, key: string) => Number(datum[key] ?? 0)
const share = (datum: Datum, key: string) => read(datum, key) / (props.series.reduce((sum, item) => sum + read(datum, item.key), 0) || 1)
const describe = (datum: Datum) => [datum[props.x], ...props.series.map((item) => `${item.label} ${props.format(read(datum, item.key))}`)].join(', ')
</script>

<template>
  <TooltipProvider :delay-duration="0">
    <div class="flex flex-col gap-4">
      <div class="grid grid-cols-[2.5rem_1fr] gap-x-3 gap-y-2">
        <div class="relative" :style="{ height: `${height}px` }" aria-hidden="true">
          <span
            v-for="value in scale"
            :key="value"
            class="absolute right-0 translate-y-1/2 text-[11px] text-muted-foreground tabular-nums"
            :style="{ bottom: `${value * 100}%` }"
          >
            {{ n(value, 'percent') }}
          </span>
        </div>
        <div class="relative flex gap-2" :style="{ height: `${height}px` }">
          <span
            v-for="value in scale"
            :key="value"
            class="absolute inset-x-0 border-t border-dashed border-(--vis-axis-grid-color)"
            :style="{ bottom: `${value * 100}%` }"
            aria-hidden="true"
          />
          <Tooltip v-for="datum in data" :key="String(datum[x])">
            <TooltipTrigger as-child>
              <div class="relative flex h-full flex-1 justify-center rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring/50" tabindex="0" role="img" :aria-label="describe(datum)">
                <div class="flex h-full w-full max-w-11 flex-col overflow-hidden rounded-xl">
                  <div v-for="item in series" :key="item.key" class="basis-0" :style="{ flexGrow: read(datum, item.key), background: item.color }" />
                </div>
              </div>
            </TooltipTrigger>
            <TooltipContent class="space-y-1">
              <p class="font-medium">
                {{ datum[x] }}
              </p>
              <p v-for="item in series" :key="item.key" class="flex items-center gap-2">
                <span class="size-2 rounded-[2px]" :style="{ background: item.color }" />
                <span class="flex-1">{{ item.label }}</span>
                <span class="tabular-nums">{{ format(read(datum, item.key)) }}</span>
                <span class="w-9 text-right tabular-nums opacity-70">{{ n(share(datum, item.key), 'percent') }}</span>
              </p>
            </TooltipContent>
          </Tooltip>
        </div>
        <span />
        <div class="flex gap-2" aria-hidden="true">
          <span
            v-for="(datum, index) in data"
            :key="String(datum[x])"
            class="flex-1 truncate text-center text-[11px]"
            :class="index === highlight ? 'font-semibold text-foreground' : 'text-muted-foreground'"
          >
            {{ datum[x] }}
          </span>
        </div>
      </div>
      <ul v-if="series.length > 1" class="flex divide-x pl-[3.25rem] text-xs">
        <li v-for="item in series" :key="item.key" class="flex min-w-0 flex-1 items-center gap-2 px-4 first:pl-0 last:pr-0">
          <span class="size-2.5 shrink-0 rounded-[3px]" :style="{ background: item.color }" aria-hidden="true" />
          <span class="min-w-0 flex-1 truncate text-foreground/80">{{ item.label }}</span>
          <span v-if="item.total" class="tabular-nums text-muted-foreground">{{ item.total }}</span>
        </li>
      </ul>
    </div>
  </TooltipProvider>
</template>
