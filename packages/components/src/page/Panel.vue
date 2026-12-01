<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

defineProps<{ title: string; flush?: boolean; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <section :class="cn('flex min-w-0 flex-col overflow-hidden rounded-xl border bg-card', $props.class)">
    <header class="flex min-h-14 items-center justify-between gap-3 px-5 pt-3 pb-2">
      <h2 class="truncate text-[15px] font-semibold tracking-tight">
        {{ title }}
      </h2>
      <div class="flex shrink-0 items-center gap-2">
        <slot name="actions" />
      </div>
    </header>
    <div :class="flush ? 'border-t' : 'flex flex-1 flex-col gap-4 px-5 pb-5'">
      <slot />
    </div>
  </section>
</template>
