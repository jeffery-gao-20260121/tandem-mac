<script setup lang="ts">
import { useLanguage } from '@tandem/composables'
import { Toaster } from '@tandem/shadcn/components/sonner'
import { Outlet } from '@tanstack/vue-router'
import { TanStackRouterDevtools } from '@tanstack/vue-router-devtools'

useLanguage()
</script>

<template>
  <Outlet />
  <Toaster />
  <TanStackRouterDevtools position="bottom-right" />
</template>
