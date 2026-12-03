<script setup lang="ts">
import { UserRoundX } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardDescription, CardFooter, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { Logo } from '../components'

const { t } = useI18n()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Card class="w-full max-w-100 gap-6 rounded-2xl py-8 text-center shadow-xs">
      <CardHeader class="justify-items-center gap-3 px-8">
        <Logo class="text-primary" />
        <span class="grid size-12 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
          <UserRoundX class="size-5" />
        </span>
        <CardTitle class="text-lg tracking-tight">
          {{ t('auth.pending') }}
        </CardTitle>
        <CardDescription>{{ t('auth.contact') }}</CardDescription>
      </CardHeader>
      <CardFooter class="px-8">
        <Button variant="outline" class="w-full" as-child>
          <Link to="/login">
            {{ t('auth.switch') }}
          </Link>
        </Button>
      </CardFooter>
    </Card>
  </main>
</template>
