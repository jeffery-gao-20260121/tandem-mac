<script setup lang="ts">
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@tandem/shadcn/components/command'
import { useNavigate } from '@tanstack/vue-router'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useActions, useAreas } from './menu'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const navigate = useNavigate()
const areas = useAreas()
const actions = useActions()

useEventListener(document, 'keydown', (event) => {
  if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey)) return
  event.preventDefault()
  open.value = !open.value
})
</script>

<template>
  <CommandDialog v-model:open="open" :title="t('shell.command')" :description="t('shell.palette')">
    <CommandInput :placeholder="t('shell.palette')" />
    <CommandList>
      <CommandEmpty>{{ t('shell.nothing') }}</CommandEmpty>
      <CommandGroup v-for="area in areas" :key="area.key" :heading="t(area.label)">
        <CommandItem v-for="item in area.entries" :key="item.label" :value="`${area.key} ${item.label} ${item.title}`" @select="open = false; navigate(item.link)">
          <component :is="item.icon" />
          {{ item.title }}
        </CommandItem>
      </CommandGroup>
      <CommandGroup :heading="t('shell.assistant')">
        <CommandItem v-for="item in actions" :key="item.label" :value="`${item.label} ${item.title}`" @select="open = false; navigate(item.link)">
          <component :is="item.icon" />
          {{ item.title }}
        </CommandItem>
      </CommandGroup>
    </CommandList>
  </CommandDialog>
</template>
