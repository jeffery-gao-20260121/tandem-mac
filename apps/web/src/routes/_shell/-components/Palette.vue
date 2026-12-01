<script setup lang="ts">
import { CommandDialog, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@tandem/shadcn/components/command'
import { useNavigate } from '@tanstack/vue-router'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { actions, areas, pages } from './menu'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const navigate = useNavigate()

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
        <CommandItem v-for="item in pages(area)" :key="item.label" :value="item.label" @select="open = false; navigate(item.link)">
          <component :is="item.icon" />
          {{ t(item.label) }}
        </CommandItem>
      </CommandGroup>
      <CommandGroup :heading="t('shell.assistant')">
        <CommandItem v-for="item in actions" :key="item.label" :value="item.label" @select="open = false; navigate(item.link)">
          <component :is="item.icon" />
          {{ t(item.label) }}
        </CommandItem>
      </CommandGroup>
    </CommandList>
  </CommandDialog>
</template>
