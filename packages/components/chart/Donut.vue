<script setup lang="ts">
import { VisDonut, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

type Item = { label: string; value: number; color: string; detail?: string }

const props = withDefaults(defineProps<{ items: Item[]; total: string; caption?: string; size?: number }>(), { caption: undefined, size: 168 })

const { n } = useI18n()

const sum = computed(() => props.items.reduce((total, item) => total + item.value, 0) || 1)
const value = (item: Item) => item.value
const color = (item: Item) => item.color
</script>

<template>
  <div class="flex flex-col items-center gap-5">
    <div class="relative shrink-0" :style="{ width: `${size}px`, height: `${size}px` }">
      <VisSingleContainer :data="items" :height="size" :width="size">
        <VisDonut :value="value" :color="color" :arc-width="18" :pad-angle="0.03" :corner-radius="3" />
      </VisSingleContainer>
      <div class="pointer-events-none absolute inset-0 grid place-content-center text-center">
        <span class="text-3xl leading-none font-semibold tracking-tight">{{ total }}</span>
        <span v-if="caption" class="mt-1.5 text-xs text-muted-foreground">{{ caption }}</span>
      </div>
    </div>
    <ul class="grid w-full grid-cols-2 gap-x-6 gap-y-2.5">
      <li v-for="item in items" :key="item.label" class="flex min-w-0 items-center gap-2" :title="item.detail">
        <span class="size-2.5 shrink-0 rounded-[3px]" :style="{ background: item.color }" aria-hidden="true" />
        <span class="min-w-0 flex-1 truncate">{{ item.label }}</span>
        <span class="font-medium tabular-nums">{{ n(item.value / sum, 'percent') }}</span>
      </li>
    </ul>
  </div>
</template>
