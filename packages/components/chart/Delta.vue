<script setup lang="ts">
import type { Change } from './series'
import { ArrowDownRight, ArrowRight, ArrowUpRight } from '@lucide/vue'

defineProps<{ change: Change }>()

const arrows = { up: ArrowUpRight, down: ArrowDownRight, flat: ArrowRight }
const tones = { good: 'text-good', bad: 'text-bad', neutral: 'text-muted-foreground' }
</script>

<template>
  <span class="inline-flex shrink-0 items-center gap-0.5 font-medium tabular-nums" :class="tones[change.tone]">
    <component :is="arrows[change.direction]" class="size-3.5" aria-hidden="true" />
    {{ change.text }}
  </span>
</template>
