<script setup lang="ts">
import { CircleAlert, LogIn, ShieldCheck } from '@lucide/vue'
import { Password } from '@tandem/models/api'
import { code, reset, status } from '@tandem/queries'
import { useLoginAdmin } from '@tandem/queries/api'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { Field, FieldError, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { Separator } from '@tandem/shadcn/components/separator'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from '@tanstack/vue-form'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Logo } from '../components'

const route = getRouteApi('/login')
const search = route.useSearch()
const enabled = route.useLoaderData()
const navigate = useNavigate()
const queryClient = useQueryClient()

const { t } = useI18n()

const { mutate, isPending, error } = useLoginAdmin({
  mutation: { meta: { quiet: true }, onSuccess: (me) => reset(queryClient, me).then(() => navigate({ href: search.value.next })) },
})

const form = useForm({
  defaultValues: { password: '' },
  onSubmit: ({ value }) => mutate({ data: value }),
})

const failure = computed(() => {
  if (!error.value) return undefined
  return status(error.value) === 401 ? t('login.wrong') : t(`error.${code(error.value)}`)
})

function start() {
  navigate({ href: `/api/auth/login?${new URLSearchParams({ next: search.value.next })}`, reloadDocument: true })
}
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Card class="w-full max-w-100 gap-6 rounded-2xl py-8 shadow-xs">
      <CardHeader class="justify-items-center gap-3 px-8 text-center">
        <Logo class="text-primary" />
        <CardTitle class="text-lg tracking-tight">
          {{ t('login.title') }}
        </CardTitle>
        <CardDescription>{{ enabled ? t('login.description') : t('login.only') }}</CardDescription>
      </CardHeader>
      <CardContent class="grid gap-5 px-8">
        <Alert v-if="search.error" variant="destructive">
          <CircleAlert />
          <AlertDescription>{{ t(`reason.${search.error}`) }}</AlertDescription>
        </Alert>
        <template v-if="enabled">
          <Button class="w-full" @click="start">
            <LogIn />
            {{ t('login.oidc') }}
          </Button>
          <div class="flex items-center gap-3 text-xs text-muted-foreground">
            <Separator class="flex-1" />
            {{ t('login.admin') }}
            <Separator class="flex-1" />
          </div>
        </template>
        <form class="grid gap-3" @submit.prevent="form.handleSubmit">
          <form.Field v-slot="{ field }" name="password" :validators="{ onSubmit: Password.shape.password.min(1) }">
            <Field :data-invalid="!!failure || !field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('login.password') }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="password"
                autocomplete="current-password"
                :model-value="field.state.value"
                :aria-invalid="!!failure || !field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="failure">
                {{ failure }}
              </FieldError>
            </Field>
          </form.Field>
          <Button type="submit" variant="outline" :disabled="isPending">
            <ShieldCheck />
            {{ t('login.enter') }}
          </Button>
        </form>
      </CardContent>
    </Card>
  </main>
</template>
