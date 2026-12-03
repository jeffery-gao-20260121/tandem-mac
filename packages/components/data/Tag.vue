<script setup lang="ts">
import type { Tone } from './tones'
import { Badge } from '@tandem/shadcn/components/badge'
import { tones } from './tones'

withDefaults(defineProps<{ tone?: Tone; dot?: boolean }>(), { tone: 'gray', dot: false })
</script>

<template>
  <Badge class="rounded-md border-0 px-1.5" :class="tones[tone]">
    <span v-if="dot" class="size-1.5 rounded-full bg-current" aria-hidden="true" />
    <slot />
  </Badge>
</template>
