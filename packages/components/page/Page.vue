<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="flex min-h-full flex-col">
    <header class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 border-b px-6 py-4">
      <div class="min-w-0">
        <h1 class="truncate text-lg font-semibold tracking-tight">
          {{ title }}
        </h1>
        <div v-if="description || $slots.description" class="mt-0.5 truncate text-muted-foreground">
          <slot name="description">
            {{ description }}
          </slot>
        </div>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </header>
    <div class="flex flex-col gap-4 p-6">
      <div v-if="$slots.filters" class="flex flex-wrap items-center gap-2">
        <slot name="filters" />
      </div>
      <slot />
    </div>
  </div>
</template>
