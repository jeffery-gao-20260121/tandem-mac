<script setup lang="ts" generic="T extends string">
import type { Option } from '@tandem/models'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'

defineProps<{ options: Option<T>[]; label: string }>()

const model = defineModel<T>({ required: true })
</script>

<template>
  <ToggleGroup
    :model-value="model"
    type="single"
    class="gap-0 rounded-lg border bg-muted p-0.5"
    :aria-label="label"
    @update:model-value="(value) => value && (model = value as T)"
  >
    <ToggleGroupItem
      v-for="option in options"
      :key="option.value"
      :value="option.value"
      class="h-7 rounded-md px-2.5 text-xs font-normal text-muted-foreground hover:bg-transparent data-[state=on]:bg-backgrounddata-[state=on]:font-medium data-[state=on]:text-foreground data-[state=on]:shadow-xs"
    >
      {{ option.label }}
    </ToggleGroupItem>
  </ToggleGroup>
</template>
