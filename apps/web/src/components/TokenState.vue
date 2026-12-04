<script setup lang="ts">
import type { Token } from '@tandem/models/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ token: Pick<Token, 'revoked_at' | 'seen_at'> }>()

const { t } = useI18n()

const tones = { active: 'green', pending: 'blue', revoked: 'gray' } as const
const state = computed(() => (props.token.revoked_at ? 'revoked' : props.token.seen_at ? 'active' : 'pending'))
</script>

<template>
  <Badge :variant="tones[state]" dot>
    {{ t(`token.${state}`) }}
  </Badge>
</template>
