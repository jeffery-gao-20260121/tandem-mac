<script setup lang="ts">
import { CalendarDays } from '@lucide/vue'
import { Choice } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { Range } from '@tandem/models'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const model = defineModel<Range>({ default: 'week' })

const options = useOptions('range', Range.options)
</script>

<template>
  <Choice v-model="model" :options="options" :label="t('term.range')" :icon="CalendarDays" />
</template>
