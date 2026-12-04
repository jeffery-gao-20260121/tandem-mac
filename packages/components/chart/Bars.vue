<script setup lang="ts">
import type { Bar } from './series'
import type { Component } from 'vue'
import { computed } from 'vue'
import Delta from './Delta.vue'
import { palette } from './series'

const props = withDefaults(defineProps<{ items: Bar[]; label: string; format: (value: number) => string; max?: number; icon?: Component; columns?: 1 | 2 }>(), {
  max: undefined,
  icon: undefined,
  columns: 1,
})

defineSlots<{ actions?: (props: { item: Bar; index: number }) => unknown }>()

const top = computed(() => props.max ?? (Math.max(0, ...props.items.map((item) => item.value ?? 0)) || 1))
const share = (item: Bar) => `${Math.min(1, Math.max(0, (item.value ?? 0) / top.value)) * 100}%`
const color = (item: Bar) => item.color ?? palette[0]
const text = (item: Bar) => (item.value === null ? '—' : props.format(item.value))
</script>

<template>
  <ol class="grid gap-x-6 gap-y-1.5" :class="columns === 2 && 'md:grid-flow-col md:grid-cols-2'" :style="columns === 2 ? { gridTemplateRows: `repeat(${Math.ceil(items.length / 2)}, auto)` } : undefined" :aria-label="label">
    <li v-for="(item, index) in items" :key="item.id ?? item.label" class="flex min-w-0 items-center gap-3">
      <span v-if="icon" class="grid size-9 shrink-0 place-items-center rounded-lg" :style="{ background: `color-mix(in oklab, ${color(item)} 12%, transparent)`, color: color(item) }" aria-hidden="true">
        <component :is="icon" class="size-4" />
      </span>
      <div class="relative isolate flex h-9 min-w-0 flex-1 items-center gap-2 overflow-hidden rounded-full bg-muted/70 px-3.5" :title="`${item.label} · ${label} ${text(item)}`">
        <span class="absolute inset-y-0 left-0 -z-10 rounded-full" :style="{ width: share(item), background: `color-mix(in oklab, ${color(item)} 22%, transparent)` }" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate">
          {{ item.label }}
          <span v-if="item.detail" class="ml-1.5 text-xs text-foreground/70 tabular-nums">{{ item.detail }}</span>
        </span>
        <Delta v-if="item.change" :change="item.change" />
        <span class="shrink-0 font-medium tabular-nums">{{ text(item) }}</span>
      </div>
      <slot name="actions" :item="item" :index="index" />
    </li>
  </ol>
</template>
