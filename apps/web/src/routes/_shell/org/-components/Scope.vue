<script setup lang="ts">
import { Waypoints } from '@lucide/vue'
import { useListReportScopes } from '@tandem/queries/api'
import { useI18n } from 'vue-i18n'
import { ScopePicker } from '../../../../components'

const model = defineModel<string>({ required: true })

const { t } = useI18n()

const { data: choices } = useListReportScopes()
</script>

<template>
  <ScopePicker v-if="choices" v-model="model" class="w-64" :choices="choices" :label="t('report.scope')" :icon="Waypoints" />
</template>
