<script setup lang="ts">
import { Building2, ChevronRight, LogOut } from '@lucide/vue'
import { reset } from '@tandem/queries'
import { useGetMe, useSwitchOrganization } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@tandem/shadcn/components/card'
import { useQueryClient } from '@tanstack/vue-query'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { Logo } from '../components'
import { useSignOut } from '../composables'

const route = getRouteApi('/organizations')
const search = route.useSearch()
const navigate = useNavigate()
const queryClient = useQueryClient()

const { t } = useI18n()

const { data: me } = useGetMe()
const { mutate: enter, isPending } = useSwitchOrganization({
  mutation: { onSuccess: (entered) => reset(queryClient, entered).then(() => navigate({ href: search.value.next })) },
})
const { mutate: leave } = useSignOut()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Card class="w-full max-w-100 gap-6 rounded-2xl py-8 shadow-xs">
      <CardHeader class="justify-items-center gap-3 px-8 text-center">
        <Logo class="text-primary" />
        <CardTitle class="text-lg tracking-tight">
          {{ t('chooser.title') }}
        </CardTitle>
        <CardDescription>{{ t('chooser.description') }}</CardDescription>
      </CardHeader>
      <CardContent class="grid gap-2 px-8">
        <Button
          v-for="organization in me?.organizations"
          :key="organization.id"
          variant="outline"
          class="h-11 w-full justify-start font-normal"
          :disabled="isPending"
          @click="enter({ data: { organization: organization.id } })"
        >
          <Building2 class="text-muted-foreground" />
          <span class="min-w-0 flex-1 truncate text-left">{{ organization.name }}</span>
          <ChevronRight class="text-muted-foreground" />
        </Button>
      </CardContent>
      <CardFooter class="justify-center px-8">
        <Button variant="link" size="sm" class="text-muted-foreground" @click="leave()">
          <LogOut />
          {{ t('shell.logout') }}
        </Button>
      </CardFooter>
    </Card>
  </main>
</template>
