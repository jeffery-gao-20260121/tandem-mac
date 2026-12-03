<script setup lang="ts">
import type { Deletion } from '@tandem/models/api'
import { TriangleAlert } from '@lucide/vue'
import { DeletionPatch } from '@tandem/models/api'
import { useResolveAdminDeletion } from '@tandem/queries/api'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldLabel } from '@tandem/shadcn/components/field'
import { Textarea } from '@tandem/shadcn/components/textarea'
import { useForm } from '@tanstack/vue-form'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ deletion: Deletion }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const { mutate, isPending } = useResolveAdminDeletion()

const defaults: DeletionPatch = { status: 'rejected', note: '' }

const form = useForm({
  defaultValues: defaults,
  onSubmit: ({ value }) => mutate({ id: props.deletion.id, data: { status: value.status, note: value.note?.trim() || undefined } }, { onSuccess: () => (open.value = false) }),
})

function resolve(status: DeletionPatch['status']) {
  form.setFieldValue('status', status)
  form.handleSubmit()
}

watch(open, (value) => {
  if (value) form.reset()
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg">
      <form class="grid gap-6" @submit.prevent>
        <DialogHeader>
          <DialogTitle>{{ t('deletions.title', { name: deletion.name }) }}</DialogTitle>
          <DialogDescription>{{ deletion.email }}</DialogDescription>
        </DialogHeader>
        <Alert variant="destructive">
          <TriangleAlert />
          <AlertDescription>{{ t('deletions.warning') }}</AlertDescription>
        </Alert>
        <form.Field v-slot="{ field }" name="note" :validators="{ onChange: DeletionPatch.shape.note }">
          <Field :data-invalid="!field.state.meta.isValid">
            <FieldLabel :for="field.name">
              {{ t('term.note') }}
            </FieldLabel>
            <Textarea
              :id="field.name"
              :model-value="field.state.value"
              :aria-invalid="!field.state.meta.isValid"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="!field.state.meta.isValid">
              {{ t('deletions.invalid') }}
            </FieldError>
            <FieldDescription v-else>
              {{ t('deletions.optional') }}
            </FieldDescription>
          </Field>
        </form.Field>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="button" variant="outline" :disabled="isPending" @click="resolve('rejected')">
            {{ t('deletions.reject') }}
          </Button>
          <Button type="button" variant="destructive" class="bg-none" :disabled="isPending" @click="resolve('done')">
            {{ t('deletions.approve') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
