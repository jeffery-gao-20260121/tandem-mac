<script setup lang="ts">
import type { Unit } from '@tandem/models/api'
import { Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { UnitInput } from '@tandem/models/api'
import { useCreateUnit, useListUnits, useUpdateUnit } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { branches } from '../../../../../utils'

const props = withDefaults(defineProps<{ unit?: Unit; parent?: string }>(), { unit: undefined, parent: '' })

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ saved: [unit: Unit] }>()

const { t } = useI18n()
const allows = useAccess()

const { data: units } = useListUnits()
const create = useCreateUnit()
const update = useUpdateUnit()

const parents = computed(() => [
  ...(allows({ permission: 'iam.units.write', anchors: ['organization'] }) ? [{ value: '', label: t('units.top') }] : []),
  ...branches(units.value ?? []).filter((option) => allows({ permission: 'iam.units.write', anchors: [`unit:${option.value}`] })),
])

const draft = () => ({ parent: props.unit?.parent ?? props.parent, slug: props.unit?.slug ?? '', name: props.unit?.name ?? '', kind: props.unit?.kind ?? '' })

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => {
    const options = {
      onSuccess: (unit: Unit) => {
        open.value = false
        emit('saved', unit)
      },
    }
    if (props.unit) update.mutate({ unit: encodeURIComponent(props.unit.path), data: { slug: value.slug, name: value.name, kind: value.kind } }, options)
    else create.mutate({ data: { slug: value.slug, name: value.name, kind: value.kind || undefined, parent: value.parent || undefined } }, options)
  },
})

watch(open, (value) => {
  if (value) form.reset(draft())
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ unit ? t('units.edit') : t('units.create') }}</DialogTitle>
          <DialogDescription>{{ unit ? unit.path : t('units.about') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-if="!unit" v-slot="{ field }" name="parent">
            <Field>
              <FieldLabel>{{ t('units.parent') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="parents" :label="t('units.parent')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: UnitInput.shape.name }">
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
          <form.Field v-slot="{ field }" name="slug" :validators="{ onChange: UnitInput.shape.slug }">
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
                {{ unit ? t('units.renamed') : t('units.slug') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="kind">
            <Field>
              <FieldLabel :for="field.name">
                {{ t('term.kind') }}
              </FieldLabel>
              <Input :id="field.name" maxlength="100" :placeholder="t('units.kinds')" :model-value="field.state.value" @update:model-value="(value) => field.handleChange(String(value))" />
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
            {{ unit ? t('ui.save') : t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
