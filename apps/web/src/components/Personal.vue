<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { useI18n } from 'vue-i18n'
import { useIdentity } from '../composables'

const { t } = useI18n()
const { impersonating } = useIdentity()
</script>

<template>
  <Tooltip v-if="impersonating">
    <TooltipTrigger as-child>
      <span class="inline-flex w-fit cursor-not-allowed" tabindex="0">
        <slot :disabled="true" />
      </span>
    </TooltipTrigger>
    <TooltipContent class="max-w-64">
      {{ t('error.impersonation') }}
    </TooltipContent>
  </Tooltip>
  <slot v-else :disabled="false" />
</template>
