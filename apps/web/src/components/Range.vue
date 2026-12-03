<script setup lang="ts">
import type { Span } from '@tandem/models/api'
import { midnight } from '@tandem/common'
import { Segment } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { GetMyReportParams } from '@tandem/models/api'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ span?: Span }>(), { span: undefined })

const model = defineModel<NonNullable<GetMyReportParams['range']>>({ required: true })

const { t, d } = useI18n()

const options = useOptions('range', GetMyReportParams.shape.range.unwrap().options)
</script>

<template>
  <Segment v-model="model" :options="options" :label="t('term.range')" />
  <span v-if="span" class="text-xs text-muted-foreground tabular-nums">{{ d(midnight(span.from), 'day') }} – {{ d(midnight(span.to), 'day') }}</span>
</template>
