<script setup lang="ts">
import { UserRoundX } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import { useI18n } from 'vue-i18n'
import Logo from '../components/Logo.vue'

const { t } = useI18n()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <section class="w-full max-w-[400px] space-y-6 rounded-2xl border bg-card p-8 text-center shadow-xs">
      <Logo class="mx-auto text-primary" />
      <span class="mx-auto grid size-12 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
        <UserRoundX class="size-5" />
      </span>
      <div class="space-y-1.5">
        <h1 class="text-lg font-semibold tracking-tight">
          {{ t('auth.pending') }}
        </h1>
        <p class="text-muted-foreground">
          {{ t('auth.contact', { name: '陈默' }) }}
        </p>
      </div>
      <Button variant="outline" class="w-full">
        {{ t('auth.switch') }}
      </Button>
    </section>
  </main>
</template>
