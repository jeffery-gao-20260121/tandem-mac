<script setup lang="ts">
import type { Status } from '@tandem/models'
import { Tag } from '@tandem/components'
import { useI18n } from 'vue-i18n'

defineProps<{ value: Status }>()

const { t } = useI18n()

const tones = { active: 'green', idle: 'gray', silent: 'orange', pending: 'blue', revoked: 'gray', missing: 'red' } as const
</script>

<template>
  <Tag :tone="tones[value]" dot>
    {{ t(`status.${value}`) }}
  </Tag>
</template>
