<script setup lang="ts">
import type { Group } from '@tandem/models/api'
import { GroupInput } from '@tandem/models/api'
import { useCreateGroup, useRenameGroup } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ group?: Group }>(), { group: undefined })

const open = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ saved: [group: Group] }>()

const { t } = useI18n()

const create = useCreateGroup()
const rename = useRenameGroup()

const draft = (): GroupInput => ({ slug: props.group?.slug ?? '', name: props.group?.name ?? '' })

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => {
    const options = {
      onSuccess: (group: Group) => {
        open.value = false
        emit('saved', group)
      },
    }
    if (props.group) rename.mutate({ group: props.group.slug, data: { name: value.name } }, options)
    else create.mutate({ data: value }, options)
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
          <DialogTitle>{{ group ? t('groups.rename') : t('groups.create') }}</DialogTitle>
          <DialogDescription>{{ group ? group.slug : t('groups.about') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-if="!group" v-slot="{ field }" name="slug" :validators="{ onChange: GroupInput.shape.slug }">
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
                {{ t('groups.fixed') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: GroupInput.shape.name }">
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
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="create.isPending.value || rename.isPending.value">
            {{ group ? t('ui.save') : t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
