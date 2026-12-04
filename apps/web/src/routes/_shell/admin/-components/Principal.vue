<script setup lang="ts">
import { UsersRound } from '@lucide/vue'
import { parse } from '@tandem/common'
import { Person } from '@tandem/components'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ principal: string; name: string; email?: string | null; size?: number | null }>(), { email: null, size: null })

const { t, n } = useI18n()

const subject = computed(() => parse(props.principal))
</script>

<template>
  <Person v-if="subject.type === 'user'" :name="name || (email ?? subject.value)" :detail="email ?? subject.value" />
  <span v-else class="inline-flex min-w-0 items-center gap-2">
    <span class="grid size-7 shrink-0 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
      <UsersRound class="size-3.5" />
    </span>
    <span class="flex min-w-0 flex-col">
      <span class="truncate">{{ name }}</span>
      <span class="truncate text-xs text-muted-foreground">{{ size === null ? subject.value : t('count.members', { n: n(size, 'integer') }, size) }}</span>
    </span>
  </span>
</template>
