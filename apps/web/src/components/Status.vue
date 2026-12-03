<script setup lang="ts">
import type { Activity } from '@tandem/models/api'
import { Tag } from '@tandem/components'
import { useI18n } from 'vue-i18n'

defineProps<{ value: Activity['plugin'] }>()

const { t } = useI18n()

const tones = { normal: 'green', stale: 'gray', silent: 'orange', unbound: 'red' } as const
</script>

<template>
  <Tag :tone="tones[value]" dot>
    {{ t(`status.${value}`) }}
  </Tag>
</template>
