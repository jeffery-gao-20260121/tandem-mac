<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
import { code } from '@tandem/queries'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { useI18n } from 'vue-i18n'

defineProps<{ error: unknown }>()

const { t } = useI18n()
</script>

<template>
  <Empty class="border bg-card">
    <EmptyHeader>
      <EmptyMedia variant="icon">
        <CircleAlert />
      </EmptyMedia>
      <EmptyTitle>{{ t('failure.title') }}</EmptyTitle>
      <EmptyDescription>{{ t(`error.${code(error)}`) }}</EmptyDescription>
    </EmptyHeader>
  </Empty>
</template>
