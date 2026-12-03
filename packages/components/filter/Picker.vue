<script setup lang="ts" generic="T extends string">
import type { Option } from './option'
import type { Component } from 'vue'
import { Check, ChevronsUpDown } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import {
  Combobox,
  ComboboxAnchor,
  ComboboxEmpty,
  ComboboxGroup,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxList,
  ComboboxTrigger,
  ComboboxViewport,
} from '@tandem/shadcn/components/combobox'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{ options: Option<T>[]; label: string; icon?: Component; disabled?: boolean }>(), { icon: undefined, disabled: false })

const model = defineModel<T>({ required: true })

const { t } = useI18n()

const selected = computed(() => props.options.find((option) => option.value === model.value))
const groups = computed(() =>
  props.options.reduce<Array<{ heading?: string; options: Option<T>[] }>>((list, option) => {
    const last = list.at(-1)
    if (last && last.heading === option.group) last.options.push(option)
    else list.push({ heading: option.group, options: [option] })
    return list
  }, []),
)
</script>

<template>
  <Combobox :model-value="model" :disabled="disabled" @update:model-value="(value) => (model = value as T)">
    <ComboboxAnchor as-child>
      <ComboboxTrigger as-child>
        <Button variant="outline" size="sm" class="justify-between font-normal" :disabled="disabled" v-bind="$attrs">
          <component :is="icon" v-if="icon" class="text-muted-foreground" />
          <span class="truncate" :class="{ 'text-muted-foreground': !selected }">{{ selected?.label ?? label }}</span>
          <ChevronsUpDown class="ml-auto text-muted-foreground" />
        </Button>
      </ComboboxTrigger>
    </ComboboxAnchor>
    <ComboboxList align="start" class="w-(--reka-combobox-trigger-width) min-w-64">
      <ComboboxInput :placeholder="t('ui.search')" :aria-label="label" />
      <ComboboxEmpty>{{ t('ui.empty') }}</ComboboxEmpty>
      <ComboboxViewport>
        <ComboboxGroup v-for="(group, index) in groups" :key="index" :heading="group.heading">
          <ComboboxItem
            v-for="option in group.options"
            :key="option.value"
            :value="option.value"
            :text-value="`${option.label} ${option.detail ?? ''}`"
            :style="option.depth ? { paddingLeft: `${0.5 + option.depth}rem` } : undefined"
          >
            <span class="truncate">{{ option.label }}</span>
            <span class="ml-auto flex shrink-0 items-center gap-2 pl-3">
              <span v-if="option.detail" class="max-w-40 truncate text-xs text-muted-foreground">{{ option.detail }}</span>
              <ComboboxItemIndicator class="ml-0">
                <Check />
              </ComboboxItemIndicator>
            </span>
          </ComboboxItem>
        </ComboboxGroup>
      </ComboboxViewport>
    </ComboboxList>
  </Combobox>
</template>
