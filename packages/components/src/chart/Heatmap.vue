<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  days: Array<{ date: Date; value: number | null }>
  format: (value: number) => string
  summary: string
}>()

const { t, d } = useI18n()

const active = ref<number>()
const tones = ['bg-border', 'bg-ramp-3/20', 'bg-ramp-3/45', 'bg-ramp-3/70', 'bg-ramp-3']
const top = computed(() => Math.max(1, ...props.days.map((day) => day.value ?? 0)))
const weeks = computed(() => Math.ceil(props.days.length / 7))
const tone = (value: number | null) => (value === null ? '' : tones[value && Math.ceil((value / top.value) * 4)])
const at = (week: number, row: number) => (week - 1) * 7 + row - 1
const months = computed(() => Array.from({ length: weeks.value }, (_week, week) => props.days.slice(week * 7, week * 7 + 7).find((day) => day.date.getDate() === 1)))
const readout = computed(() => {
  const day = active.value === undefined ? undefined : props.days[active.value]
  return day && day.value !== null ? `${d(day.date, 'day')} ${d(day.date, 'weekday')} · ${props.format(day.value)}` : props.summary
})
</script>

<template>
  <div class="space-y-3">
    <div
      class="grid gap-[3px]"
      :style="{ gridTemplateColumns: `auto repeat(${weeks}, minmax(0, 1fr))` }"
      role="img"
      :aria-label="summary"
      @pointerleave="active = undefined"
    >
      <span />
      <span v-for="(first, week) in months" :key="`month-${week}`" class="h-4 text-[11px] whitespace-nowrap text-muted-foreground">
        {{ first ? d(first.date, 'month') : '' }}
      </span>
      <template v-for="row in 7" :key="`row-${row}`">
        <span class="flex items-center pr-1.5 text-[11px] leading-none text-muted-foreground">
          {{ row % 2 && row < 7 ? d(days[row - 1]!.date, 'initial') : '' }}
        </span>
        <span
          v-for="week in weeks"
          :key="`cell-${week}-${row}`"
          class="aspect-square rounded-[2px]"
          :class="[tone(days[at(week, row)]?.value ?? null), active === at(week, row) && 'ring-1 ring-foreground/60']"
          @pointerenter="active = at(week, row)"
        />
      </template>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 text-xs text-muted-foreground">
      <span class="tabular-nums" aria-live="polite">{{ readout }}</span>
      <span class="flex items-center gap-1" aria-hidden="true">
        {{ t('ui.less') }}
        <span v-for="item in tones" :key="item" class="size-2.5 rounded-[2px]" :class="item" />
        {{ t('ui.more') }}
      </span>
    </div>
  </div>
</template>
