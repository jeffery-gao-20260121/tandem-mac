<script setup lang="ts">
import { Check } from '@lucide/vue'
import { Person, Tag } from '@tandem/components'
import { useListSystemOrganizationMembers } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Command, CommandEmpty, CommandInput, CommandItem, CommandList } from '@tandem/shadcn/components/command'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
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
const { data: candidates, isPending } = useListSystemOrganizationMembers(organization, { query: { enabled: open } })

const name = computed(() => me.value?.organizations.find((item) => item.id === organization.value)?.name ?? '')
const current = computed(() => (me.value?.organization?.id === organization.value ? me.value.member?.email : undefined))

const picked = ref<string>()
watch(target, () => (picked.value = undefined))

const selected = computed(() => {
  const list = candidates.value ?? []
  const wanted = picked.value ?? target.value?.member ?? current.value
  return list.find((item) => item.email === wanted)?.email ?? (list.find((item) => item.admin) ?? list[0])?.email
})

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
      <p v-else-if="!candidates?.length" class="rounded-lg border border-dashed py-8 text-center text-muted-foreground">
        {{ t('impersonation.empty') }}
      </p>
      <Command v-else :model-value="selected" selection-behavior="replace" class="rounded-lg border" @update:model-value="(value) => (picked = String(value))">
        <CommandInput :placeholder="t('impersonation.search')" />
        <CommandList class="max-h-72 p-1">
          <CommandEmpty>{{ t('impersonation.none') }}</CommandEmpty>
          <CommandItem v-for="item in candidates" :key="item.email" :value="item.email" class="gap-3 px-2.5 py-2">
            <Person :name="item.name" :detail="item.email" class="flex-1" />
            <span v-if="item.unit" class="truncate font-mono text-xs text-muted-foreground">{{ item.unit }}</span>
            <Tag v-if="item.email === current" tone="orange">
              {{ t('impersonation.current') }}
            </Tag>
            <Tag v-else-if="item.admin" tone="blue">
              {{ t('impersonation.admin') }}
            </Tag>
            <Check class="size-4 text-primary" :class="{ invisible: item.email !== selected }" />
          </CommandItem>
        </CommandList>
      </Command>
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
