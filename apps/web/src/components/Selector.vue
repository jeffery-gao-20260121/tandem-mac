<script setup lang="ts">
import type { Field } from '../utils'
import { Plus, X } from '@lucide/vue'
import { Choice } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { Input } from '@tandem/shadcn/components/input'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ fields: Field[]; disabled?: boolean }>()

const model = defineModel<Record<string, string>>({ required: true })

const { t } = useI18n()

const conditions = computed(() => Object.entries(model.value))
const spare = computed(() => props.fields.find((field) => !(field.key in model.value))?.key)
const options = (key: string) => props.fields.filter((field) => field.key === key || !(field.key in model.value)).map((field) => ({ value: field.key, label: field.label }))
const limit = (key: string) => props.fields.find((field) => field.key === key)?.length

const rename = (from: string, to: string) => (model.value = Object.fromEntries(conditions.value.map(([key, pattern]) => [key === from ? to : key, pattern])))
const change = (key: string, pattern: string) => (model.value = { ...model.value, [key]: pattern })
const remove = (key: string) => (model.value = Object.fromEntries(conditions.value.filter(([other]) => other !== key)))
const add = (key: string) => (model.value = { ...model.value, [key]: '' })
</script>

<template>
  <div class="grid gap-3">
    <div v-for="([key, pattern], index) in conditions" :key="index" class="flex items-center gap-2">
      <span class="w-8 shrink-0 text-right text-xs text-muted-foreground">{{ t(index ? 'ui.and' : 'ui.when') }}</span>
      <Choice :model-value="key" class="h-8 w-32" :options="options(key)" :label="t('ui.field')" :disabled="disabled" @update:model-value="(next) => rename(key, next)" />
      <span class="text-muted-foreground" aria-hidden="true">=</span>
      <Input
        :model-value="pattern"
        class="h-8 flex-1 font-mono"
        :maxlength="limit(key)"
        :placeholder="t('ui.pattern')"
        :aria-label="t('ui.pattern')"
        :disabled="disabled"
        @update:model-value="(value) => change(key, String(value))"
      />
      <Button v-if="!disabled && conditions.length > 1" type="button" variant="ghost" size="icon-xs" class="text-muted-foreground" :aria-label="t('ui.remove')" @click="remove(key)">
        <X />
      </Button>
    </div>
    <Button v-if="!disabled && spare" type="button" variant="link" size="xs" class="h-auto w-fit px-0 font-normal" @click="add(spare)">
      <Plus />
      {{ t('ui.condition') }}
    </Button>
  </div>
</template>
