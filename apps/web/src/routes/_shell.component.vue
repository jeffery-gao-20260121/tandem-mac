<script setup lang="ts">
import { SidebarProvider } from '@tandem/shadcn/components/sidebar'
import { Outlet } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Navigation, Palette, Rail, Topbar, usePage } from './_shell/-components'

const { t } = useI18n()
const page = usePage()
const palette = ref(false)

useTitle(computed(() => (page.value ? `${t(page.value)} · Tandem` : 'Tandem')))
</script>

<template>
  <SidebarProvider class="h-svh bg-muted">
    <Rail @command="palette = true" />
    <div class="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-2xl border bg-card shadow-xs">
      <Navigation @command="palette = true" />
      <div class="flex min-w-0 flex-1 flex-col">
        <Topbar @search="palette = true" />
        <main class="min-h-0 flex-1 overflow-y-auto" data-scroll-restoration-id="main">
          <Outlet />
        </main>
      </div>
    </div>
    <Palette v-model:open="palette" />
  </SidebarProvider>
</template>
