<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { cn } from 'cn'

defineProps<{ title: string; description?: string; flush?: boolean; loading?: boolean; message?: string; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <section :class="cn('flex min-w-0 flex-col overflow-hidden rounded-xl border bg-card', $props.class)">
    <header class="flex min-h-14 items-center justify-between gap-3 px-5 pt-3.5 pb-2.5">
      <div class="min-w-0">
        <h2 class="truncate text-[15px] font-semibold tracking-tight">
          {{ title }}
        </h2>
        <p v-if="description" class="mt-0.5 truncate text-xs text-muted-foreground" :title="description">
          {{ description }}
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <slot name="actions" />
      </div>
    </header>
    <div v-if="loading" class="flex flex-1 flex-col px-5 pb-5">
      <Skeleton class="min-h-36 flex-1 rounded-lg bg-foreground/6" />
    </div>
    <p v-else-if="message" class="flex min-h-36 flex-1 items-center justify-center px-5 pb-5 text-center text-muted-foreground">
      {{ message }}
    </p>
    <div v-else :class="flush ? 'border-t' : 'flex flex-1 flex-col gap-4 px-5 pb-5'">
      <slot />
    </div>
  </section>
</template>
