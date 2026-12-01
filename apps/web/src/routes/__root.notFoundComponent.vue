<script setup lang="ts">
import { FileQuestion } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import Logo from '../components/Logo.vue'

const { t } = useI18n()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <section class="w-full max-w-100 space-y-6 rounded-2xl border bg-card p-8 text-center shadow-xs">
      <Logo class="mx-auto text-primary" />
      <span class="mx-auto grid size-12 place-items-center rounded-full bg-muted text-muted-foreground" aria-hidden="true">
        <FileQuestion class="size-5" />
      </span>
      <div class="space-y-1.5">
        <h1 class="text-lg font-semibold tracking-tight">
          {{ t('missing.title') }}
        </h1>
        <p class="text-muted-foreground">
          {{ t('missing.detail') }}
        </p>
      </div>
      <Button class="w-full" as-child>
        <Link to="/">{{ t('missing.back') }}</Link>
      </Button>
    </section>
  </main>
</template>
