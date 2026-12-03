<script setup lang="ts">
import type { OrganizationSummary } from '@tandem/models/api'
import { OrganizationInput } from '@tandem/models/api'
import { useCreateSystemOrganization, useUpdateSystemOrganization } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ organization: Partial<OrganizationSummary> }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const create = useCreateSystemOrganization()
const update = useUpdateSystemOrganization()

const draft = (organization: Partial<OrganizationSummary>): OrganizationInput => ({ name: organization.name ?? '' })

const form = useForm({
  defaultValues: draft(props.organization),
  onSubmit: ({ value }) => {
    const options = { onSuccess: () => (open.value = false) }
    if (props.organization.id) update.mutate({ organization: props.organization.id, data: { name: value.name } }, options)
    else create.mutate({ data: value }, options)
  },
})

watch(open, (value) => {
  if (value) form.reset(draft(props.organization))
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t(organization.id ? 'organizations.rename' : 'organizations.create') }}</DialogTitle>
          <DialogDescription>{{ organization.id ? organization.name : t('organizations.founder') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: OrganizationInput.shape.name }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.label') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('organizations.invalid.name') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-if="!organization.id" v-slot="{ field }" name="external_id" :validators="{ onChange: OrganizationInput.shape.external_id }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('organizations.external') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value ?? ''"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value) || undefined)"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('organizations.invalid.external') }}
              </FieldError>
              <FieldDescription v-else>
                {{ t('organizations.optional') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-if="!organization.id" v-slot="{ field }" name="admin" :validators="{ onChange: OrganizationInput.shape.admin }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('organizations.admin.label') }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="email"
                placeholder="name@example.com"
                :model-value="field.state.value ?? ''"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value).trim() || undefined)"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('organizations.invalid.admin') }}
              </FieldError>
              <FieldDescription v-else>
                {{ t('organizations.admin.detail') }}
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
            {{ t(organization.id ? 'ui.save' : 'ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
