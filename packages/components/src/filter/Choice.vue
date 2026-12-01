<script setup lang="ts" generic="T extends string">
import type { Option } from '@tandem/models'
import type { Component } from 'vue'
import { ChevronDown } from '@lucide/vue'
import { Button } from '@tandem/shadcn/components/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@tandem/shadcn/components/dropdown-menu'
import { computed } from 'vue'

defineOptions({ inheritAttrs: false })

const props = defineProps<{ options: Option<T>[]; label: string; icon?: Component; fixed?: boolean }>()

const model = defineModel<T>({ required: true })

const selected = computed(() => props.options.find((option) => option.value === model.value)?.label)
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button variant="outline" size="sm" class="font-normal" v-bind="$attrs">
        <component :is="icon" v-if="icon" class="text-muted-foreground" />
        <template v-if="fixed">
          {{ label }}
        </template>
        <template v-else>
          <span class="sr-only">{{ label }}</span>
          {{ selected }}
        </template>
        <ChevronDown class="ml-auto text-muted-foreground" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="min-w-(--reka-dropdown-menu-trigger-width)">
      <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
        {{ label }}
      </DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuRadioGroup v-model="model">
        <DropdownMenuRadioItem v-for="option in options" :key="option.value" :value="option.value">
          {{ option.label }}
        </DropdownMenuRadioItem>
      </DropdownMenuRadioGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
