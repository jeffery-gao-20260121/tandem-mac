<script setup lang="ts">
import { Price, Rates } from '@tandem/models/api'
import { useSaveSystemPrice } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { useForm } from '@tanstack/vue-form'
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ price: Partial<Price> }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const { mutate, isPending } = useSaveSystemPrice()

const identifier = Price.shape.model.min(1).max(64)

const rates = [
  { name: 'input', label: 'term.input' },
  { name: 'output', label: 'term.output' },
  { name: 'cache_read', label: 'term.read' },
  { name: 'cache_write_5m', label: 'term.short' },
  { name: 'cache_write_1h', label: 'term.long' },
] as const

const draft = (price: Partial<Price>): Partial<Price> => ({ effective: new Date().toISOString().slice(0, 10), ...price })

const form = useForm({
  defaultValues: draft(props.price),
  onSubmit: ({ value }) => {
    const { model, effective, ...rates } = Price.parse(value)
    mutate({ model, effective, data: rates }, { onSuccess: () => (open.value = false) })
  },
})

watch(open, (value) => {
  if (value) form.reset(draft(props.price))
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-lg">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t(price.effective ? 'prices.edit' : 'prices.add') }}</DialogTitle>
          <DialogDescription>{{ price.effective ? `${price.model} · ${price.effective}` : t('prices.note') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <template v-if="!price.effective">
            <form.Field v-slot="{ field }" name="model" :validators="{ onChange: identifier }">
              <Field :data-invalid="!field.state.meta.isValid">
                <FieldLabel :for="field.name">
                  {{ t('term.model') }}
                </FieldLabel>
                <Input
                  :id="field.name"
                  class="font-mono"
                  :model-value="field.state.value ?? ''"
                  :aria-invalid="!field.state.meta.isValid"
                  @update:model-value="(value) => field.handleChange(String(value).trim())"
                  @blur="field.handleBlur"
                />
                <FieldError v-if="!field.state.meta.isValid">
                  {{ t('prices.invalid.model') }}
                </FieldError>
                <FieldDescription v-else>
                  {{ t('prices.model') }}
                </FieldDescription>
              </Field>
            </form.Field>
            <form.Field v-slot="{ field }" name="effective" :validators="{ onChange: Price.shape.effective }">
              <Field :data-invalid="!field.state.meta.isValid">
                <FieldLabel :for="field.name">
                  {{ t('term.effective') }}
                </FieldLabel>
                <Input
                  :id="field.name"
                  type="date"
                  :model-value="field.state.value ?? ''"
                  :aria-invalid="!field.state.meta.isValid"
                  @update:model-value="(value) => field.handleChange(String(value))"
                  @blur="field.handleBlur"
                />
                <FieldError v-if="!field.state.meta.isValid">
                  {{ t('prices.invalid.effective') }}
                </FieldError>
                <FieldDescription v-else>
                  {{ t('prices.effective') }}
                </FieldDescription>
              </Field>
            </form.Field>
          </template>
          <FieldSet>
            <FieldLegend variant="label">
              {{ t('prices.rates') }}
            </FieldLegend>
            <div class="grid gap-3 sm:grid-cols-2">
              <form.Field v-for="rate in rates" :key="rate.name" v-slot="{ field }" :name="rate.name" :validators="{ onChange: Rates.shape[rate.name] }">
                <Field :data-invalid="!field.state.meta.isValid">
                  <FieldLabel :for="field.name">
                    {{ t(rate.label) }}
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
                    {{ t('prices.invalid.rate') }}
                  </FieldError>
                </Field>
              </form.Field>
            </div>
          </FieldSet>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="isPending">
            {{ t('ui.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
