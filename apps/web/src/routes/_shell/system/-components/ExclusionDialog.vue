<script setup lang="ts">
import { Picker } from '@tandem/components'
import { createMemberBodyEmailMax } from '@tandem/models/api'
import { useCreateSystemExclusion, useListSystemOrganizations } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Selector } from '../../../../components'
import { useRegistry } from '../../../../composables'
import { complete, trimmed } from '../../../../utils'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { registry, label } = useRegistry()
const { mutate, isPending } = useCreateSystemExclusion()
const { data: directory } = useListSystemOrganizations(() => ({ limit: 200 }), { query: { enabled: open } })

const fields = computed(() => [...(registry.value?.labels ?? []).map((item) => ({ key: item.key, label: label(item.key), length: item.length })), { key: 'email', label: label('email'), length: createMemberBodyEmailMax }])
const scopes = computed(() => [{ value: '', label: t('exclusions.everywhere') }, ...(directory.value?.items ?? []).map((item) => ({ value: item.id, label: item.name }))])

const organization = ref('')
const selector = ref<Record<string, string>>({})
const valid = computed(() => complete(selector.value, fields.value))

watch(open, (value) => {
  if (!value) return
  organization.value = ''
  selector.value = { [fields.value[0].key]: '' }
})

function submit() {
  mutate({ data: { organization: organization.value || undefined, selector: trimmed(selector.value) } }, { onSuccess: () => (open.value = false) })
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg">
      <form class="grid gap-6" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ t('exclusions.create') }}</DialogTitle>
          <DialogDescription>{{ t('exclusions.forward') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <Field>
            <FieldLabel>{{ t('exclusions.scope') }}</FieldLabel>
            <Picker v-model="organization" class="w-full" :options="scopes" :label="t('exclusions.scope')" />
          </Field>
          <Field>
            <FieldLabel>{{ t('exclusions.conditions') }}</FieldLabel>
            <Selector v-model="selector" :fields="fields" />
            <FieldDescription>{{ t('exclusions.hint') }}</FieldDescription>
          </Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="!valid || isPending">
            {{ t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
