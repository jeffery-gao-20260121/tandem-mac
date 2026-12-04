<script setup lang="ts">
import type { Project } from '@tandem/models/api'
import { Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { ProjectInput } from '@tandem/models/api'
import { useCreateProject, useListUnits, useUpdateProject } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { branches } from '../../../../utils'

const props = withDefaults(defineProps<{ project?: Project; unit?: string | null }>(), { project: undefined, unit: null })

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ saved: [project: Project] }>()

const { t } = useI18n()
const allows = useAccess()

const { data: units } = useListUnits({ query: { enabled: computed(() => allows({ permission: 'iam.units.read' })) } })
const create = useCreateProject()
const update = useUpdateProject()

const current = computed(() => props.project?.unit ?? props.unit)
const owners = computed(() => [{ value: '', label: t('scope.organization') }, ...(units.value ? branches(units.value) : current.value ? [{ value: current.value, label: current.value }] : [])])
const budget = ProjectInput.shape.budget

const draft = () => ({
  slug: props.project?.slug ?? '',
  name: props.project?.name ?? '',
  kind: props.project?.kind ?? '',
  unit: props.project?.unit ?? props.unit ?? '',
  budget: props.project?.budget ?? undefined,
})

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => {
    const options = {
      onSuccess: (project: Project) => {
        open.value = false
        emit('saved', project)
      },
    }
    if (props.project) update.mutate({ project: props.project.slug, data: { name: value.name, kind: value.kind, unit: value.unit || null, budget: value.budget ?? null } }, options)
    else create.mutate({ data: { slug: value.slug, name: value.name, kind: value.kind || undefined, unit: value.unit || undefined, budget: value.budget } }, options)
  },
})

watch(open, (value) => {
  if (value) form.reset(draft())
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-lg">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ project ? t('projects.edit') : t('projects.create') }}</DialogTitle>
          <DialogDescription>{{ project ? project.slug : t('projects.about') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-if="!project" v-slot="{ field }" name="slug" :validators="{ onChange: ProjectInput.shape.slug }">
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
                {{ t('projects.fixed') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: ProjectInput.shape.name }">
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
          <form.Field v-slot="{ field }" name="kind">
            <Field>
              <FieldLabel :for="field.name">
                {{ t('term.kind') }}
              </FieldLabel>
              <Input :id="field.name" maxlength="100" :placeholder="t('projects.kinds')" :model-value="field.state.value" @update:model-value="(value) => field.handleChange(String(value))" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="unit">
            <Field>
              <FieldLabel>{{ t('term.owner') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="owners" :label="t('projects.owner')" @update:model-value="field.handleChange" />
              <FieldDescription>{{ t('projects.ownership') }}</FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="budget" :validators="{ onChange: ({ value }) => budget.safeParse(value).error }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.budget') }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="number"
                min="0"
                step="any"
                :model-value="field.state.value ?? ''"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(value === '' ? undefined : Number(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('projects.invalid') }}
              </FieldError>
              <FieldDescription v-else>
                {{ t('projects.soft') }}
              </FieldDescription>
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
            {{ project ? t('ui.save') : t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
