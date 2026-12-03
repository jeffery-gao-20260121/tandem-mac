<script setup lang="ts">
import { Period } from '@tandem/models/api'
import { useRecomputeCosts } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const { mutate, isPending } = useRecomputeCosts()

const bounds = [
  { name: 'from', label: 'prices.from' },
  { name: 'to', label: 'prices.to' },
] as const

const today = () => new Date().toISOString().slice(0, 10)

const period = (): Period => ({ from: today(), to: today() })

const form = useForm({
  defaultValues: period(),
  onSubmit: ({ value }) =>
    mutate(
      { data: value },
      {
        onSuccess: ({ updated }) => {
          toast.success(t('prices.recomputed', updated))
          open.value = false
        },
      },
    ),
})

watch(open, (value) => {
  if (value) form.reset(period())
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-md">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t('prices.recompute') }}</DialogTitle>
          <DialogDescription>{{ t('prices.period') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="grid gap-3 sm:grid-cols-2">
          <form.Field v-for="bound in bounds" :key="bound.name" v-slot="{ field }" :name="bound.name" :validators="{ onChange: Period.shape[bound.name] }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t(bound.label) }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="date"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('prices.invalid.effective') }}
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
          <Button type="submit" :disabled="isPending">
            {{ t('prices.recompute') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
