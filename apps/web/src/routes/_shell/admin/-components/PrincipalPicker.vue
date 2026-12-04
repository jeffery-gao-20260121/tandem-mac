<script setup lang="ts">
import type { Principal } from '@tandem/models/api'
import { Check, ChevronsUpDown, UserRound, UsersRound } from '@lucide/vue'
import { useListPrincipals } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import {
  Combobox,
  ComboboxAnchor,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxList,
  ComboboxTrigger,
  ComboboxViewport,
} from '@tandem/shadcn/components/combobox'
import { keepPreviousData } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const model = defineModel<string>({ required: true })

const { t, n } = useI18n()

const query = ref('')
const search = refDebounced(query, 250)
const chosen = ref<Principal>()

const { data, isFetching } = useListPrincipals(() => ({ q: search.value.trim() || undefined, limit: 20 }), { query: { placeholderData: keepPreviousData } })

const label = computed(() => (chosen.value?.principal === model.value ? chosen.value.name : model.value))

function pick(value: unknown) {
  chosen.value = data.value?.items.find((item) => item.principal === value)
  model.value = String(value ?? '')
}
</script>

<template>
  <Combobox :model-value="model" ignore-filter @update:model-value="pick">
    <ComboboxAnchor as-child>
      <ComboboxTrigger as-child>
        <Button variant="outline" size="sm" class="w-full justify-between font-normal" v-bind="$attrs">
          <span class="truncate" :class="{ 'text-muted-foreground': !model }">{{ label || t('bindings.principal') }}</span>
          <ChevronsUpDown class="ml-auto text-muted-foreground" />
        </Button>
      </ComboboxTrigger>
    </ComboboxAnchor>
    <ComboboxList align="start" class="w-(--reka-combobox-trigger-width) min-w-72">
      <ComboboxInput v-model="query" :placeholder="t('bindings.search')" :aria-label="t('bindings.principal')" />
      <ComboboxEmpty>{{ isFetching ? t('ui.loading') : t('ui.empty') }}</ComboboxEmpty>
      <ComboboxViewport class="p-1">
        <ComboboxItem v-for="item in data?.items" :key="item.principal" :value="item.principal">
          <component :is="item.size === null ? UserRound : UsersRound" class="text-muted-foreground" />
          <span class="flex min-w-0 flex-col">
            <span class="truncate">{{ item.name }}</span>
            <span class="truncate text-xs text-muted-foreground">{{ item.size === null ? item.principal.slice(5) : t('count.members', { n: n(item.size, 'integer') }, item.size) }}</span>
          </span>
          <ComboboxItemIndicator>
            <Check />
          </ComboboxItemIndicator>
        </ComboboxItem>
      </ComboboxViewport>
    </ComboboxList>
  </Combobox>
</template>
