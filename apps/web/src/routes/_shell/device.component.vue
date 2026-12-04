<script setup lang="ts">
import { CircleCheck, CircleX, MonitorSmartphone } from '@lucide/vue'
import { Page } from '@tandem/components'
import { code, status } from '@tandem/queries'
import { useDecideDevice, useGetDevice, useGetMe } from '@tandem/queries/api'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { Input } from '@tandem/shadcn/components/input'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Personal } from '../../components'

const route = getRouteApi('/_shell/device')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t, d } = useI18n()
const { data: me } = useGetMe()
const typed = ref(search.value.user_code)

const request = useGetDevice(() => ({ user_code: search.value.user_code }), {
  query: { enabled: computed(() => search.value.user_code !== ''), staleTime: Number.POSITIVE_INFINITY, retry: false },
})

const decision = useDecideDevice({ mutation: { meta: { quiet: true, invalidate: false } } })
const decide = (approve: boolean) => decision.mutate({ data: { user_code: search.value.user_code, approve } })
const approved = computed(() => decision.variables.value?.data.approve)

watch(
  () => search.value.user_code,
  (value) => {
    typed.value = value
    decision.reset()
  },
)

const failure = computed(() => {
  const error = decision.error.value ?? request.error.value
  if (!error) return ''
  if (status(error) === 404) return t('device.unknown')
  return t(`error.${code(error)}`)
})

const submit = () => navigate({ search: { user_code: typed.value.trim().toUpperCase() } })
</script>

<template>
  <Page :title="t('device.title')">
    <Card class="mx-auto w-full max-w-md">
      <CardHeader>
        <div class="mb-2 grid size-10 place-items-center rounded-lg bg-primary/10 text-primary">
          <MonitorSmartphone class="size-5" />
        </div>
        <CardTitle>{{ t('device.title') }}</CardTitle>
        <CardDescription>{{ t('device.description') }}</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-col gap-4">
        <div v-if="decision.isSuccess.value" class="flex items-start gap-3">
          <CircleCheck v-if="approved" class="size-5 shrink-0 text-good" />
          <CircleX v-else class="size-5 shrink-0 text-muted-foreground" />
          <p>{{ t(approved ? 'device.approved' : 'device.denied') }}</p>
        </div>
        <form v-else-if="!search.user_code || request.isError.value" class="flex flex-col gap-2" @submit.prevent="submit">
          <label for="code" class="text-sm font-medium">{{ t('device.code') }}</label>
          <div class="flex gap-2">
            <Input id="code" v-model="typed" placeholder="XXXX-XXXX" autocomplete="off" class="font-mono uppercase" />
            <Button type="submit" :disabled="!typed.trim()">
              {{ t('device.next') }}
            </Button>
          </div>
        </form>
        <p v-else-if="request.isPending.value" class="text-muted-foreground">
          {{ t('device.loading') }}
        </p>
        <dl v-else-if="request.data.value" class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2">
          <dt class="text-muted-foreground">
            {{ t('device.code') }}
          </dt>
          <dd class="font-mono text-lg font-semibold tracking-widest">
            {{ search.user_code }}
          </dd>
          <dt class="text-muted-foreground">
            {{ t('device.client') }}
          </dt>
          <dd>{{ request.data.value.client_id }}</dd>
          <dt class="text-muted-foreground">
            {{ t('device.requested') }}
          </dt>
          <dd>{{ d(new Date(request.data.value.created_at), 'time') }}</dd>
          <dt class="text-muted-foreground">
            {{ t('device.account') }}
          </dt>
          <dd class="truncate">
            {{ me?.member?.email ?? '—' }}
          </dd>
        </dl>
        <Alert v-if="failure" variant="destructive">
          <AlertDescription>{{ failure }}</AlertDescription>
        </Alert>
      </CardContent>
      <CardFooter v-if="request.data.value && !decision.isSuccess.value" class="justify-end gap-2">
        <Personal v-slot="{ disabled }">
          <Button variant="outline" :disabled="disabled || decision.isPending.value" @click="decide(false)">
            {{ t('device.deny') }}
          </Button>
        </Personal>
        <Personal v-slot="{ disabled }">
          <Button :disabled="disabled || decision.isPending.value" @click="decide(true)">
            {{ t('device.approve') }}
          </Button>
        </Personal>
      </CardFooter>
    </Card>
  </Page>
</template>
