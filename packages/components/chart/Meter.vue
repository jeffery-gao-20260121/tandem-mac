<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ items: Array<{ label: string; value: number; color?: string }> }>()

const { n } = useI18n()
</script>

<template>
  <ul class="space-y-4">
    <li v-for="item in items" :key="item.label" class="grid grid-cols-[minmax(0,1fr)_7.5rem_2.5rem] items-center gap-3">
      <span class="flex min-w-0 items-center gap-2.5">
        <span class="size-2.5 shrink-0 rounded-[3px]" :style="{ background: item.color ?? 'var(--chart-1)' }" aria-hidden="true" />
        <span class="truncate">{{ item.label }}</span>
      </span>
      <span class="h-1.5 overflow-hidden rounded-full bg-border" aria-hidden="true">
        <span class="block h-full rounded-full" :style="{ width: `${item.value * 100}%`, background: item.color ?? 'var(--chart-1)' }" />
      </span>
      <span class="text-right tabular-nums text-muted-foreground">{{ n(item.value, 'percent') }}</span>
    </li>
  </ul>
</template>
