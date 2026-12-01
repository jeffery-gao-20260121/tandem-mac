<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ items: Array<{ label: string; value: number; detail?: string }> }>()

const { n } = useI18n()

const peak = computed(() => Math.max(...props.items.map((item) => item.value)))
</script>

<template>
  <ul class="space-y-4">
    <li v-for="item in items" :key="item.label" class="space-y-2">
      <div class="flex items-center justify-between gap-3">
        <span class="truncate">
          {{ item.label }}
          <span v-if="item.detail" class="ml-1.5 text-xs text-muted-foreground">{{ item.detail }}</span>
        </span>
        <span class="font-medium tabular-nums">{{ n(item.value, 'percent') }}</span>
      </div>
      <div class="h-4.5 overflow-hidden rounded-md bg-[repeating-linear-gradient(135deg,#ebebeb_0_5px,#f7f7f7_5px_10px)]" aria-hidden="true">
        <div
          class="h-full rounded-md bg-linear-to-r"
          :class="item.value === peak ? 'from-primary to-primary/60' : 'from-primary/30 to-primary/10'"
          :style="{ width: `${item.value * 100}%` }"
        />
      </div>
    </li>
  </ul>
</template>
