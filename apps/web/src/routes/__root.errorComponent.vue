<script setup lang="ts">
import type { ErrorComponentProps } from '@tanstack/vue-router'
import { CircleAlert, DoorClosed } from '@lucide/vue'
import { code } from '@tandem/queries'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardDescription, CardFooter, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { useRouter } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { Logo } from '../components'
import { Closed } from '../utils'

const props = defineProps<ErrorComponentProps>()

const closed = props.error instanceof Closed

const { t } = useI18n()
const router = useRouter()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Card class="w-full max-w-100 gap-6 rounded-2xl py-8 text-center shadow-xs">
      <CardHeader class="justify-items-center gap-3 px-8">
        <Logo class="text-primary" />
        <span v-if="closed" class="grid size-12 place-items-center rounded-full bg-muted text-muted-foreground" aria-hidden="true">
          <DoorClosed class="size-5" />
        </span>
        <span v-else class="grid size-12 place-items-center rounded-full bg-bad/10 text-bad" aria-hidden="true">
          <CircleAlert class="size-5" />
        </span>
        <CardTitle class="text-lg tracking-tight">
          {{ closed ? t('login.closed.title') : t('failure.title') }}
        </CardTitle>
        <CardDescription>{{ closed ? t('login.closed.detail') : t(`error.${code(error)}`) }}</CardDescription>
      </CardHeader>
      <CardFooter v-if="!closed" class="px-8">
        <Button class="w-full" @click="router.invalidate()">
          {{ t('ui.retry') }}
        </Button>
      </CardFooter>
    </Card>
  </main>
</template>
