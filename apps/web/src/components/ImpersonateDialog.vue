<script setup lang="ts">
import type { Candidate } from '@tandem/models/api'
import { Check, Search, Users } from '@lucide/vue'
import { Person } from '@tandem/components'
import { useListSystemOrganizationMembers } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia } from '@tandem/shadcn/components/empty'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { keepPreviousData } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { ListboxContent, ListboxFilter, ListboxItem, ListboxRoot, ListboxVirtualizer } from 'reka-ui'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity, useImpersonation, useOrganization } from '../composables'

const { t } = useI18n()
const { me } = useIdentity()
const { target, close } = useImpersonation()
const { enter, entering } = useOrganization()

const open = computed({
  get: () => !!target.value,
  set: (value) => {
    if (!value) close()
  },
})
const organization = computed(() => target.value?.organization ?? '')
const query = ref('')
const typed = refDebounced(query, 250)
const { data: candidates, isPending } = useListSystemOrganizationMembers(organization, () => ({ limit: 200, q: typed.value || undefined }), { query: { enabled: open, placeholderData: keepPreviousData } })
const list = computed(() => candidates.value?.items ?? [])

const name = computed(() => me.value?.organizations.find((item) => item.id === organization.value)?.name ?? '')
const current = computed(() => (me.value?.organization?.id === organization.value ? me.value.member?.email : undefined))

const picked = ref<string>()
watch(target, () => {
  picked.value = undefined
  query.value = ''
})

const selected = computed(() => {
  const wanted = picked.value ?? target.value?.member ?? current.value
  return list.value.find((item) => item.email === wanted)?.email ?? (list.value.find((item) => item.admin) ?? list.value[0])?.email
})
const label = (item: Candidate) => `${item.name} ${item.email}`

function start() {
  if (selected.value) enter({ organization: organization.value, member: selected.value }, { onSuccess: close })
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="gap-5 sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ t('impersonation.title', { organization: name }) }}</DialogTitle>
        <DialogDescription>{{ t('impersonation.detail') }}</DialogDescription>
      </DialogHeader>
      <div v-if="isPending" class="flex flex-col gap-2">
        <Skeleton v-for="index in 4" :key="index" class="h-11 rounded-md bg-foreground/6" />
      </div>
      <Empty v-else-if="!list.length && !typed" class="bg-muted/60 p-6 shadow-none md:p-6">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <Users />
          </EmptyMedia>
          <EmptyDescription>{{ t('impersonation.empty') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
      <ListboxRoot v-else :model-value="selected" selection-behavior="replace" class="flex flex-col overflow-hidden rounded-lg border" @update:model-value="(value) => (picked = String(value))">
        <div class="flex h-9 items-center gap-2 border-b px-3">
          <Search class="size-4 shrink-0 opacity-50" aria-hidden="true" />
          <ListboxFilter v-model="query" auto-focus :placeholder="t('impersonation.search')" class="flex h-9 w-full bg-transparent text-sm outline-hidden placeholder:text-muted-foreground" />
        </div>
        <ListboxContent class="max-h-72 overflow-y-auto p-1">
          <p v-if="!list.length" class="py-6 text-center text-muted-foreground">
            {{ t('impersonation.none') }}
          </p>
          <ListboxVirtualizer v-else v-slot="{ option }" :options="list" :estimate-size="52" :text-content="label">
            <ListboxItem :value="option.email" class="flex h-[52px] w-full cursor-default items-center gap-3 rounded-sm px-2.5 text-sm outline-hidden select-none data-[highlighted]:bg-accent">
              <Person :name="option.name" :detail="option.email" class="flex-1" />
              <span v-if="option.unit" class="truncate font-mono text-xs text-muted-foreground">{{ option.unit }}</span>
              <Badge v-if="option.email === current" variant="orange">
                {{ t('impersonation.current') }}
              </Badge>
              <Badge v-else-if="option.admin" variant="blue">
                {{ t('impersonation.admin') }}
              </Badge>
              <Check class="size-4 shrink-0 text-primary" :class="{ invisible: option.email !== selected }" />
            </ListboxItem>
          </ListboxVirtualizer>
        </ListboxContent>
      </ListboxRoot>
      <DialogFooter>
        <DialogClose as-child>
          <Button type="button" variant="outline">
            {{ t('ui.cancel') }}
          </Button>
        </DialogClose>
        <Button :disabled="!selected || selected === current || entering" @click="start">
          {{ t('impersonation.start') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
