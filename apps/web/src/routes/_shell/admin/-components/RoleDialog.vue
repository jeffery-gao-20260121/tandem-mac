<script setup lang="ts">
import type { Role } from '@tandem/models/api'
import { Picker } from '@tandem/components'
import { RoleInput } from '@tandem/models/api'
import { useCreateRole, useUpdateRole } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { Textarea } from '@tandem/shadcn/components/textarea'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../../../../composables'
import Matrix from './Matrix.vue'

const props = withDefaults(defineProps<{ role?: Role }>(), { role: undefined })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { registry, title } = useRegistry()

const create = useCreateRole()
const update = useUpdateRole()

const presets = computed(() => (registry.value?.roles ?? []).filter((preset) => !preset.implicit))
const bases = computed(() => presets.value.map((preset) => ({ value: preset.slug, label: title({ slug: preset.slug, name: '', predefined: true }) })))

const draft = () => ({
  slug: props.role?.slug ?? '',
  name: props.role?.name ?? '',
  description: props.role?.description ?? '',
  base: props.role?.base ?? '',
  permissions: props.role?.permissions ?? [],
})

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => {
    const options = { onSuccess: () => (open.value = false) }
    if (props.role) update.mutate({ role: props.role.slug, data: { name: value.name, description: value.description, permissions: value.permissions } }, options)
    else create.mutate({ data: { slug: value.slug, name: value.name, description: value.description, base: value.base || undefined, permissions: value.permissions } }, options)
  },
})

function start(base: string) {
  form.setFieldValue('base', base)
  form.setFieldValue('permissions', presets.value.find((preset) => preset.slug === base)?.permissions ?? [])
}

watch(open, (value) => {
  if (value) form.reset(draft())
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-3xl">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ role ? t('roles.edit') : t('roles.create') }}</DialogTitle>
          <DialogDescription>{{ role ? role.slug : t('roles.about') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="grid gap-5 sm:grid-cols-2">
          <form.Field v-if="!role" v-slot="{ field }" name="slug" :validators="{ onChange: RoleInput.shape.slug }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.slug') }}
              </FieldLabel>
              <Input
                :id="field.name"
                class="font-mono"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value).trim())"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('ui.slug') }}
              </FieldError>
              <FieldDescription v-else>
                {{ t('roles.slug') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: RoleInput.shape.name }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.name') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('ui.required') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-if="!role" v-slot="{ field }" name="base">
            <Field>
              <FieldLabel>{{ t('roles.base') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="bases" :label="t('roles.start')" @update:model-value="start" />
              <FieldDescription>{{ t('roles.prefill') }}</FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="description" :validators="{ onChange: RoleInput.shape.description.unwrap() }">
            <Field class="sm:col-span-2">
              <FieldLabel :for="field.name">
                {{ t('term.description') }}
              </FieldLabel>
              <Textarea :id="field.name" class="min-h-16" :model-value="field.state.value" @update:model-value="(value) => field.handleChange(String(value))" @blur="field.handleBlur" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="permissions">
            <Field class="sm:col-span-2">
              <FieldLabel>{{ t('term.permissions') }}</FieldLabel>
              <Matrix editable :model-value="field.state.value" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="create.isPending.value || update.isPending.value">
            {{ role ? t('ui.save') : t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
