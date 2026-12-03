<script setup lang="ts">
import type { Key } from '@tandem/models/api'
import { Copy, TriangleAlert } from '@lucide/vue'
import { holds, scopes } from '@tandem/common'
import { useCopy } from '@tandem/composables'
import { KeyInput } from '@tandem/models/api'
import { useCreateIamKey, useCreateMyKey, useCreateSystemKey, useGetMyPermissions } from '@tandem/queries/api'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Checkbox } from '@tandem/shadcn/components/checkbox'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldContent, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../composables'

const props = withDefaults(defineProps<{ level: Key['level']; fixed?: string[] }>(), { fixed: undefined })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const copy = useCopy()
const { registry, permission } = useRegistry()
const { data: access } = useGetMyPermissions({ query: { enabled: props.level !== 'system' } })

const creators = { system: useCreateSystemKey, organization: useCreateIamKey, user: useCreateMyKey }
const { mutate, isPending, data: issued, reset } = creators[props.level]()

const expiry = props.level === 'system' ? KeyInput.shape.expires_in_days : KeyInput.shape.expires_in_days.unwrap()

const options = computed(() => {
  const held = access.value?.permissions ?? []
  return (registry.value?.permissions ?? [])
    .filter((item) => {
      if (props.level === 'system') return item.scopes.includes('system')
      if (!item.principals.includes('key') || item.scopes.includes('system')) return false
      if (props.level === 'user') return scopes(held, item.name).length > 0
      const exclusive = item.principals.every((principal) => principal === 'key')
      return item.scopes.includes('organization') && (exclusive || holds(held, { permission: item.name, anchors: ['organization'] }))
    })
    .map((item) => item.name)
})

const draft = (): KeyInput => ({
  name: '',
  permissions: props.fixed ?? (props.level === 'user' && options.value.includes('tandem.reports.read') ? ['tandem.reports.read'] : []),
  expires_in_days: props.level === 'system' ? undefined : 90,
})

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => mutate({ data: value }),
})

function toggle(list: string[], name: string, checked: boolean) {
  return checked ? [...list, name] : list.filter((item) => item !== name)
}

watch(open, (value) => {
  if (!value) return
  form.reset(draft())
  reset()
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-lg" @interact-outside="(event) => issued && event.preventDefault()">
      <template v-if="issued">
        <DialogHeader>
          <DialogTitle>{{ t('keys.issued') }}</DialogTitle>
          <DialogDescription>{{ t('keys.once') }}</DialogDescription>
        </DialogHeader>
        <div class="flex items-center gap-2 rounded-lg border bg-muted/60 py-1.5 pr-1.5 pl-3">
          <code class="min-w-0 flex-1 font-mono text-[13px] break-all">{{ issued.key }}</code>
          <Button variant="ghost" size="icon-sm" :aria-label="t('ui.copy')" @click="copy(issued.key)">
            <Copy />
          </Button>
        </div>
        <Alert variant="destructive">
          <TriangleAlert />
          <AlertDescription>{{ t('keys.warning') }}</AlertDescription>
        </Alert>
        <DialogFooter>
          <DialogClose as-child>
            <Button>{{ t('ui.done') }}</Button>
          </DialogClose>
        </DialogFooter>
      </template>
      <form v-else class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t('keys.create') }}</DialogTitle>
          <DialogDescription>{{ t('keys.once') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: KeyInput.shape.name }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.name') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                :placeholder="t('keys.placeholder')"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('keys.invalid.name') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="expires_in_days" :validators="{ onChange: ({ value }) => expiry.safeParse(value).error }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('keys.days') }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="number"
                min="1"
                max="365"
                :model-value="field.state.value ?? ''"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(value === '' ? undefined : Number(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('keys.invalid.days') }}
              </FieldError>
              <FieldDescription v-else>
                {{ t(level === 'system' ? 'keys.optional' : 'keys.range') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-if="!fixed" v-slot="{ field }" name="permissions" :validators="{ onChange: KeyInput.shape.permissions }">
            <FieldSet :data-invalid="!field.state.meta.isValid">
              <FieldLegend variant="label">
                {{ t('term.permissions') }}
              </FieldLegend>
              <FieldDescription>{{ t(`keys.narrow.${level}`) }}</FieldDescription>
              <FieldGroup class="gap-3">
                <Field v-for="name in options" :key="name" orientation="horizontal">
                  <Checkbox :id="name" :model-value="field.state.value.includes(name)" @update:model-value="(checked) => field.handleChange(toggle(field.state.value, name, checked === true))" />
                  <FieldContent>
                    <FieldLabel :for="name">
                      {{ permission(name) }}
                    </FieldLabel>
                    <FieldDescription class="font-mono text-xs">
                      {{ name }}
                    </FieldDescription>
                  </FieldContent>
                </Field>
              </FieldGroup>
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('keys.invalid.permissions') }}
              </FieldError>
            </FieldSet>
          </form.Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="isPending">
            {{ t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
