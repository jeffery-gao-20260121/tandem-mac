<script setup lang="ts">
import { Badge } from '@tandem/shadcn/components/badge'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { computed } from 'vue'

const props = withDefaults(defineProps<{ items: Array<{ key: string; label: string; title?: string }>; limit?: number }>(), { limit: 3 })

const shown = computed(() => props.items.slice(0, props.limit))
const rest = computed(() => props.items.slice(props.limit))
</script>

<template>
  <span class="flex flex-wrap items-center gap-1">
    <Badge v-for="item in shown" :key="item.key" variant="gray" :title="item.title">{{ item.label }}</Badge>
    <Tooltip v-if="rest.length">
      <TooltipTrigger as-child>
        <Badge variant="outline" class="cursor-default tabular-nums" tabindex="0">+{{ rest.length }}</Badge>
      </TooltipTrigger>
      <TooltipContent class="max-w-64">
        <span class="flex flex-wrap gap-x-2 gap-y-1">
          <span v-for="item in rest" :key="item.key">{{ item.label }}</span>
        </span>
      </TooltipContent>
    </Tooltip>
  </span>
</template>
