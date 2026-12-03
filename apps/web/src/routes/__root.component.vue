<script setup lang="ts">
import { useLanguage } from '@tandem/composables'
import { Toaster } from '@tandem/shadcn/components/sonner'
import { Outlet } from '@tanstack/vue-router'
import { TanStackRouterDevtools } from '@tanstack/vue-router-devtools'
import { useTitle } from '@vueuse/core'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePage } from '../composables'

const { t } = useI18n()
const page = usePage()

useLanguage()
useTitle(computed(() => (page.value ? `${t(page.value)} · Tandem` : 'Tandem')))
</script>

<template>
  <Outlet />
  <Toaster />
  <TanStackRouterDevtools position="bottom-right" />
</template>
