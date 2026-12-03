<script setup lang="ts">
import { Avatar, AvatarFallback } from '@tandem/shadcn/components/avatar'
import { computed } from 'vue'
import { tint } from './tones'

const props = withDefaults(defineProps<{ names: string[]; limit?: number }>(), { limit: 4 })

const shown = computed(() => props.names.slice(0, props.limit))
</script>

<template>
  <span class="flex shrink-0 -space-x-1.5" aria-hidden="true">
    <Avatar v-for="(name, index) in shown" :key="index" class="size-6 text-[11px] ring-2 ring-card" :title="name">
      <AvatarFallback class="font-semibold text-white" :style="{ background: tint(name) }">
        {{ [...name][0] }}
      </AvatarFallback>
    </Avatar>
  </span>
</template>
