<script setup lang="ts">
import { formatTimeAgoIntl } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

defineProps<{ moment: string }>()

const { d, locale } = useI18n()
</script>

<template>
  <time :datetime="moment" :title="d(new Date(moment), 'time')">{{ formatTimeAgoIntl(new Date(moment), { locale }) }}</time>
</template>
