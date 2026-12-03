<script setup lang="ts">
import type { ExportOrgReportParams } from '@tandem/models/api'
import { Download } from '@lucide/vue'
import { download } from '@tandem/common'
import { exportOrgReport } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { useMutation } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

defineProps<{ params: ExportOrgReportParams }>()

const { t } = useI18n()

const { mutate, isPending } = useMutation({
  mutationFn: (params: ExportOrgReportParams) => exportOrgReport(params),
  onSuccess: (content, params) =>
    download({
      name: `${['tandem', params.view, params.kind, new Date().toLocaleDateString('en-CA')].filter(Boolean).join('-')}.csv`,
      type: 'text/csv;charset=utf-8',
      content: `﻿${content}`,
    }),
})
</script>

<template>
  <Button size="sm" :disabled="isPending" @click="mutate(params)">
    <Download />
    {{ t('ui.export') }}
  </Button>
</template>
