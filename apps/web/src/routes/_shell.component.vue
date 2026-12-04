<script setup lang="ts">
import { UserRoundCog, VenetianMask, X } from '@lucide/vue'
import { tones } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { SidebarProvider } from '@tandem/shadcn/components/sidebar'
import { Outlet } from '@tanstack/vue-router'
import { ref } from 'vue'
import { I18nT, useI18n } from 'vue-i18n'
import { ImpersonateDialog } from '../components'
import { useIdentity, useImpersonation, useOrganization } from '../composables'
import { Navigation, Palette, Rail, Topbar } from './_shell/-components'

const { t } = useI18n()
const { me, impersonating } = useIdentity()
const { impersonate } = useImpersonation()
const { leave } = useOrganization()

const palette = ref(false)
const action = 'border-current/30 bg-transparent font-normal text-current hover:bg-white/50 hover:text-current'
</script>

<template>
  <SidebarProvider class="relative h-svh overflow-hidden bg-muted">
    <a href="#main" class="sr-only z-50 rounded-md bg-card px-3 py-2 text-sm shadow-card focus:not-sr-only focus:absolute focus:top-3 focus:left-3 focus:ring-2 focus:ring-ring/50">{{ t('shell.skip') }}</a>
    <Rail @command="palette = true" />
    <div class="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-2xl border bg-card shadow-xs">
      <Navigation @command="palette = true" />
      <div class="flex min-w-0 flex-1 flex-col">
        <div v-if="impersonating && me?.organization && me.member" class="flex shrink-0 items-center gap-2.5 border-b px-5 py-2 text-[13px]" :class="tones.orange" role="status">
          <VenetianMask class="size-4 shrink-0" aria-hidden="true" />
          <I18nT keypath="shell.banner" tag="span" class="min-w-0 flex-1 truncate">
            <template #name>
              <span class="font-semibold">{{ me.member.name }}</span>
            </template>
            <template #email>
              {{ me.member.email }}
            </template>
            <template #organization>
              <span class="font-semibold">{{ me.organization.name }}</span>
            </template>
          </I18nT>
          <Button variant="outline" size="xs" :class="action" @click="impersonate({ organization: me.organization.id })">
            <UserRoundCog />
            {{ t('impersonation.switch') }}
          </Button>
          <Button variant="outline" size="xs" :class="action" @click="leave()">
            <X />
            {{ t('impersonation.stop') }}
          </Button>
        </div>
        <Topbar @search="palette = true" />
        <main id="main" tabindex="-1" class="relative min-h-0 flex-1 overflow-y-auto bg-canvas outline-none" data-scroll-restoration-id="main">
          <Outlet />
        </main>
      </div>
    </div>
    <Palette v-model:open="palette" />
    <ImpersonateDialog />
  </SidebarProvider>
</template>
