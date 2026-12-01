<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{ items: Array<{ id: string; title: string; meta: string }> }>()

const { t } = useI18n()
</script>

<template>
  <ul v-if="items.length" class="divide-y">
    <li v-for="item in items" :key="item.id" class="py-2.5 first:pt-0 last:pb-0">
      <p class="truncate font-medium">
        {{ item.title }}
      </p>
      <p class="truncate text-xs text-muted-foreground">
        {{ item.meta }}
      </p>
    </li>
  </ul>
  <p v-else class="py-6 text-center text-muted-foreground">
    <slot name="empty">
      {{ t('ui.quiet') }}
    </slot>
  </p>
</template>
