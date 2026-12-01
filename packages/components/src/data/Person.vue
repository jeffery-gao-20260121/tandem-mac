<script setup lang="ts">
withDefaults(defineProps<{ name: string; color?: string }>(), { color: 'var(--chart-1)' })
</script>

<template>
  <span class="inline-flex min-w-0 items-center gap-2">
    <span class="grid size-5 shrink-0 place-items-center rounded-[5px] text-[11px] font-semibold text-white" :style="{ background: color }" aria-hidden="true">
      {{ [...name][0] }}
    </span>
    <span class="truncate">{{ name }}</span>
  </span>
</template>
