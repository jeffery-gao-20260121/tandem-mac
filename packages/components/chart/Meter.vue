<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Progress } from '@tandem/shadcn/components/progress'
import { cn } from 'cn'

withDefaults(defineProps<{ value: number | null; label: string; format: (value: number) => string; over?: boolean; class?: HTMLAttributes['class'] }>(), { over: false, class: undefined })
</script>

<template>
  <span :class="cn('inline-flex w-32 items-center gap-2', $props.class)">
    <Progress
      v-if="value !== null"
      :model-value="Math.min(1, value) * 100"
      :aria-label="label"
      class="h-1.5 flex-1"
      :class="{ 'bg-bad/20 [&_[data-slot=progress-indicator]]:bg-bad': over }"
    />
    <span class="ml-auto shrink-0 text-right tabular-nums" :class="{ 'text-muted-foreground': value === null, 'font-medium text-bad': over }">{{ value === null ? '—' : format(value) }}</span>
  </span>
</template>
