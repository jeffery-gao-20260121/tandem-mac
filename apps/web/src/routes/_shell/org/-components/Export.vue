<script setup lang="ts">
import { Download } from '@lucide/vue'
import { useAccess } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { useI18n } from 'vue-i18n'

defineProps<{ url: string }>()

const { t } = useI18n()
const allows = useAccess()
</script>

<template>
  <Button v-if="allows({ permission: 'tandem.reports.export' })" size="sm" as-child>
    <a :href="url" download>
      <Download />
      {{ t('ui.export') }}
    </a>
  </Button>
</template>
