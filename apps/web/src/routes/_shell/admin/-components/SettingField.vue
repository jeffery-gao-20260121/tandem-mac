<script setup lang="ts">
import type { SettingType } from '@tandem/models/api'
import { Picker } from '@tandem/components'
import { Input } from '@tandem/shadcn/components/input'
import { Switch } from '@tandem/shadcn/components/switch'
import { computed } from 'vue'
import { zones } from '../../../../utils'

const props = withDefaults(defineProps<{ type: SettingType; label: string; id?: string; disabled?: boolean; invalid?: boolean }>(), { id: undefined, disabled: false, invalid: false })

const model = defineModel<unknown>({ required: true })

const options = computed(() => {
  if (props.type.type === 'enum') return props.type.options.map((option) => ({ value: option, label: option }))
  return props.type.type === 'timezone' ? zones() : []
})
</script>

<template>
  <Switch v-if="type.type === 'bool'" :id="id" :model-value="model === true" :disabled="disabled" :aria-label="label" @update:model-value="(value) => (model = value)" />
  <Input
    v-else-if="type.type === 'integer' || type.type === 'number'"
    :id="id"
    type="number"
    class="h-8"
    :step="type.type === 'integer' ? 1 : 'any'"
    :min="type.minimum ?? undefined"
    :max="type.maximum ?? undefined"
    :model-value="typeof model === 'number' ? model : ''"
    :disabled="disabled"
    :aria-label="label"
    :aria-invalid="invalid"
    @update:model-value="(value) => (model = value === '' ? undefined : Number(value))"
  />
  <div v-else-if="options.length" class="w-full">
    <Picker :id="id" class="w-full" :model-value="String(model ?? '')" :options="options" :label="label" :disabled="disabled" @update:model-value="(value) => (model = value)" />
  </div>
  <Input v-else :id="id" class="h-8 font-mono" :model-value="String(model ?? '')" :disabled="disabled" :aria-label="label" :aria-invalid="invalid" @update:model-value="(value) => (model = String(value).trim())" />
</template>
