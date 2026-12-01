<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ items: Array<{ label: string; value: number; color: string }> }>()

const { n } = useI18n()

const total = computed(() => props.items.reduce((sum, item) => sum + item.value, 0) || 1)
const share = (value: number) => n(value / total.value, 'percent')
</script>

<template>
  <div class="space-y-2">
    <div class="flex h-2 gap-0.5" role="img" :aria-label="items.map((item) => `${item.label} ${share(item.value)}`).join(', ')">
      <span v-for="item in items" :key="item.label" class="basis-0 first:rounded-l-full last:rounded-r-full" :style="{ flexGrow: item.value, background: item.color }" />
    </div>
    <ul class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
      <li v-for="item in items" :key="item.label" class="flex items-center gap-1.5">
        <span class="size-2 rounded-full" :style="{ background: item.color }" aria-hidden="true" />
        <span class="text-foreground/80">{{ item.label }}</span>
        <span class="text-muted-foreground tabular-nums">{{ share(item.value) }}</span>
      </li>
    </ul>
  </div>
</template>
